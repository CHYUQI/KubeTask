package controller

import (
	"context"
	"fmt"
	"time"

	kubetaskv1 "kubetask.io/kubetask/api/v1"
	"kubetask.io/kubetask/internal/naming"
	"kubetask.io/kubetask/internal/tenant"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	ctrlLog "sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/robfig/cron/v3"
)

const (
	taskLabelKey = tenant.TaskLabel
)

const taskFinalizer = "kubetask.kubetask.io/finalizer"

type TaskReconciler struct {
	// embed the client.Client interface to provide methods for interacting with the Kubernetes API server.
	client.Client

	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=kubetask.kubetask.io,resources=tasks,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kubetask.kubetask.io,resources=tasks/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubetask.kubetask.io,resources=tasks/finalizers,verbs=update
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods/log,verbs=get
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create

func (r *TaskReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	// Fetch the Task instance
	task := &kubetaskv1.Task{}
	if err := r.Get(ctx, req.NamespacedName, task); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get Task")
		return ctrl.Result{}, err
	}

	log.Info("Reconciling Task", "name", task.Name, "phase", task.Status.Phase)

	// handle deletion if the Task is marked for deletion
	if !task.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, task)
	}

	// handle finalizer: add if not present,for deletion handling
	if !controllerutil.ContainsFinalizer(task, taskFinalizer) {
		controllerutil.AddFinalizer(task, taskFinalizer)
		if err := r.Update(ctx, task); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// Handle suspension
	if task.Spec.Suspend != nil && *task.Spec.Suspend {
		return r.handleSuspend(ctx, task)
	}

	// Handle resume: reset phase if it was suspended
	if task.Status.Phase == kubetaskv1.TaskSuspended {
		task.Status.Phase = kubetaskv1.TaskPending
		task.Status.Message = ""
		if err := r.Status().Update(ctx, task); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Task resumed, phase reset to Pending", "task", task.Name)
	}

	// handle 3 kinds of Task type
	// Task 名会被追加 "-<10 位 Unix 秒>" 用作 Job 名，Job 控制器再追加 5 位随机后缀用作 Pod 名。
	// 超长名字必然派生出非法的 Pod 名，这里提前判失败，不去创建注定失败的 Job。
	if len(task.Name) > naming.MaxTaskNameLength {
		return r.handleNameTooLong(ctx, task)
	}

	switch task.Spec.Type {
	case kubetaskv1.TaskTypeOneTime:
		return r.handleOneTime(ctx, task)
	case kubetaskv1.TaskTypeCron:
		return r.handleCron(ctx, task)
	case kubetaskv1.TaskTypeDelay:
		return r.handleDelay(ctx, task)
	default:
		return ctrl.Result{}, nil
	}
}

func (r *TaskReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// return a new controller managed by the manager, watching for Task resources and owning Job resources
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubetaskv1.Task{}).
		Owns(&batchv1.Job{}).
		Named("task").
		Complete(r)
}

// =============================================================================
// Deletion & Suspend
// =============================================================================

func (r *TaskReconciler) handleDeletion(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)
	log.Info("Handling Task deletion", "task", task.Name)

	jobs, err := tenant.ListTaskJobs(ctx, r.Client, task)
	if err != nil {
		return ctrl.Result{}, err
	}

	for i := range jobs {
		job := &jobs[i]
		if job.DeletionTimestamp.IsZero() {
			if err := r.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground)); err != nil {
				if !errors.IsNotFound(err) {
					log.Error(err, "Failed to delete Job", "job", job.Name)
					return ctrl.Result{}, err
				}
			}
			log.Info("Deleted Job for Task", "task", task.Name, "job", job.Name)
		}
	}

	jobs, err = tenant.ListTaskJobs(ctx, r.Client, task)
	if err != nil {
		return ctrl.Result{}, err
	}

	if len(jobs) > 0 {
		log.Info("Waiting for Jobs to be fully deleted", "task", task.Name, "remaining", len(jobs))
		return ctrl.Result{RequeueAfter: time.Second * 2}, nil
	}

	controllerutil.RemoveFinalizer(task, taskFinalizer)
	if err := r.Update(ctx, task); err != nil {
		return ctrl.Result{}, err
	}

	log.Info("Task deletion completed", "task", task.Name)
	return ctrl.Result{}, nil
}

func (r *TaskReconciler) handleSuspend(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	if task.Status.Phase != kubetaskv1.TaskSuspended {
		task.Status.Phase = kubetaskv1.TaskSuspended
		task.Status.Message = "Task is suspended"
		if err := r.Status().Update(ctx, task); err != nil {
			return ctrl.Result{}, err
		}
	}

	log.Info("Task is suspended, skipping", "task", task.Name)
	return ctrl.Result{}, nil
}

// handleNameTooLong 把超过命名上限的 Task 直接置为 Failed。
//
// Task 名本身是合法的 Kubernetes 名字，所以这类 Task 能创建成功，但派生的 Job/Pod 名会非法；
// 与其让 Job 创建时反复报错，不如在这里给出确定性的失败原因。
func (r *TaskReconciler) handleNameTooLong(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	message := fmt.Sprintf(
		"task name is too long: %d characters, limit is %d (derived Job/Pod name would exceed 63 characters)",
		len(task.Name), naming.MaxTaskNameLength)

	if task.Status.Phase == kubetaskv1.TaskFailed && task.Status.Message == message {
		return ctrl.Result{}, nil
	}

	task.Status.Phase = kubetaskv1.TaskFailed
	task.Status.Message = message
	if err := r.Status().Update(ctx, task); err != nil {
		log.Error(err, "Failed to update Task status", "task", task.Name)
		return ctrl.Result{}, err
	}

	log.Info("Task name exceeds the Job/Pod naming limit", "task", task.Name, "limit", naming.MaxTaskNameLength)
	return ctrl.Result{}, nil
}

// =============================================================================
// Task type handlers
// =============================================================================

func (r *TaskReconciler) handleOneTime(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	if r.jobExists(ctx, task) {
		log.Info("Job already exists for OneTime task", "task", task.Name)
		return r.syncJobStatus(ctx, task)
	}

	if r.taskExecutionFinished(task) {
		log.Info("OneTime task already completed, skipping", "task", task.Name)
		return ctrl.Result{}, nil
	}

	return r.createJobAndUpdateStatus(ctx, task)
}

func (r *TaskReconciler) handleCron(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	// Sync Job status before deciding whether to create the next Job, so Cron
	// tasks also update execution history/completion counters.
	if r.jobExists(ctx, task) {
		if _, err := r.syncJobStatus(ctx, task); err != nil {
			return ctrl.Result{}, err
		}
	}

	schedule, err := cron.ParseStandard(task.Spec.Schedule)
	if err != nil {
		log.Error(err, "Invalid cron expression", "schedule", task.Spec.Schedule)
		task.Status.Phase = kubetaskv1.TaskFailed
		task.Status.Message = fmt.Sprintf("Invalid cron expression: %s", task.Spec.Schedule)
		if err := r.Status().Update(ctx, task); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	now := time.Now()
	var nextTime time.Time
	if task.Status.LastScheduleTime == nil {
		nextTime = schedule.Next(task.CreationTimestamp.Time)
		// fix the case where the task was created in the past and the next schedule is also in the past
	} else {
		nextTime = schedule.Next(task.Status.LastScheduleTime.Time)
	}

	if now.Before(nextTime) {
		return ctrl.Result{RequeueAfter: nextTime.Sub(now)}, nil
	}

	if !r.concurrencyAllowed(ctx, task, schedule.Next(now)) {
		return ctrl.Result{RequeueAfter: schedule.Next(now).Sub(now)}, nil
	}

	return r.createJobAndUpdateStatus(ctx, task)
}

func (r *TaskReconciler) handleDelay(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	if task.Spec.Delay == nil {
		task.Status.Phase = kubetaskv1.TaskFailed
		task.Status.Message = "Delay task requires spec.delay"
		if err := r.Status().Update(ctx, task); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	targetTime := task.CreationTimestamp.Add(task.Spec.Delay.Duration)
	now := time.Now()

	if now.Before(targetTime) {
		waitDuration := targetTime.Sub(now)
		log.Info("Delay task not yet ready", "task", task.Name, "wait", waitDuration.Round(time.Second))
		return ctrl.Result{RequeueAfter: waitDuration}, nil
	}

	if r.jobExists(ctx, task) {
		log.Info("Job already exists for Delay task", "task", task.Name)
		return r.syncJobStatus(ctx, task)
	}

	if r.taskExecutionFinished(task) {
		log.Info("Delay task already completed, skipping", "task", task.Name)
		return ctrl.Result{}, nil
	}

	return r.createJobAndUpdateStatus(ctx, task)
}

// =============================================================================
// Shared helpers — Job creation
// =============================================================================

func (r *TaskReconciler) createJobAndUpdateStatus(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	job, err := r.constructJob(task)
	if err != nil {
		log.Error(err, "Failed to construct Job")
		return ctrl.Result{}, err
	}

	if err := r.Create(ctx, job); err != nil {
		log.Error(err, "Failed to create Job")
		return ctrl.Result{}, err
	}

	log.Info("Created Job", "task", task.Name, "job", job.Name)

	task.Status.Phase = kubetaskv1.TaskRunning
	now := metav1.Now()
	task.Status.LastStartTime = &now
	task.Status.ActiveJobs = append(task.Status.ActiveJobs, job.Name)

	if task.Spec.Type == kubetaskv1.TaskTypeCron {
		task.Status.LastScheduleTime = &now
	}

	if err := r.Status().Update(ctx, task); err != nil {
		log.Error(err, "Failed to update Task status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *TaskReconciler) jobExists(ctx context.Context, task *kubetaskv1.Task) bool {
	jobs, err := tenant.ListTaskJobs(ctx, r.Client, task)
	return err == nil && len(jobs) > 0
}

func (r *TaskReconciler) constructJob(task *kubetaskv1.Task) (*batchv1.Job, error) {
	jobName := fmt.Sprintf("%s-%d", task.Name, time.Now().Unix())

	backoffLimit := int32(3)
	if task.Spec.BackoffLimit != nil {
		backoffLimit = *task.Spec.BackoffLimit
	}

	container := corev1.Container{
		Name:      "task",
		Image:     task.Spec.Image,
		Command:   task.Spec.Command,
		Args:      task.Spec.Args,
		Env:       task.Spec.Env,
		Resources: task.Spec.Resources,
	}

	job := &batchv1.Job{
		Name:      jobName,
		Namespace: tenant.JobNamespace(task),
		Labels:    map[string]string{taskLabelKey: task.Name},
		Spec: batchv1.JobSpec{
			BackoffLimit: &backoffLimit,
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers:    []corev1.Container{container},
				},
			},
		},
	}

	if task.Spec.ActiveDeadlineSeconds != nil {
		job.Spec.ActiveDeadlineSeconds = task.Spec.ActiveDeadlineSeconds
	}
	if task.Spec.TTLSecondsAfterFinished != nil {
		job.Spec.TTLSecondsAfterFinished = task.Spec.TTLSecondsAfterFinished
	}

	if err := controllerutil.SetControllerReference(task, job, r.Scheme); err != nil {
		return nil, fmt.Errorf("failed to set owner reference: %w", err)
	}

	return job, nil
}

// =============================================================================
// Concurrency control
// =============================================================================

func (r *TaskReconciler) concurrencyAllowed(ctx context.Context, task *kubetaskv1.Task, _ time.Time) bool {
	log := ctrlLog.FromContext(ctx)

	jobs, err := tenant.ListTaskJobs(ctx, r.Client, task)
	if err != nil {
		return true
	}

	active := 0
	for _, job := range jobs {
		if job.Status.Active > 0 {
			active++
		}
	}
	if active == 0 {
		return true
	}

	switch task.Spec.ConcurrencyPolicy {
	case kubetaskv1.ConcurrencyAllow:
		return true
	case kubetaskv1.ConcurrencyForbid:
		log.Info("Skipping execution, Forbid policy", "task", task.Name, "activeJobs", active)
		return false
	case kubetaskv1.ConcurrencyReplace:
		log.Info("Replacing active Jobs", "task", task.Name)
		for i := range jobs {
			job := &jobs[i]
			if job.Status.Active > 0 {
				if err := r.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground)); err != nil {
					log.Error(err, "Failed to delete old Job", "job", job.Name)
				}
			}
		}
		return true
	default:
		return true
	}
}

// =============================================================================
// Status synchronization
// =============================================================================

func (r *TaskReconciler) syncJobStatus(ctx context.Context, task *kubetaskv1.Task) (ctrl.Result, error) {
	log := ctrlLog.FromContext(ctx)

	jobs, err := tenant.ListTaskJobs(ctx, r.Client, task)
	if err != nil {
		return ctrl.Result{}, err
	}

	activeJobs := make([]string, 0, len(jobs))
	historyIndex := make(map[string]int, len(task.Status.ExecutionHistory))
	for i, rec := range task.Status.ExecutionHistory {
		historyIndex[rec.JobName] = i
	}

	statusDirty := false

	for i := range jobs {
		job := &jobs[i]
		if !r.jobTransitioned(job) {
			// A Job remains in progress between retry Pods, when Active may be zero.
			activeJobs = append(activeJobs, job.Name)
			continue
		}

		if r.recordJobCompletion(task, job, historyIndex) {
			statusDirty = true
		}
	}

	if len(task.Status.ExecutionHistory) > 10 {
		task.Status.ExecutionHistory = task.Status.ExecutionHistory[len(task.Status.ExecutionHistory)-10:]
		statusDirty = true
	}

	if activeJobsChanged(task, activeJobs) {
		task.Status.ActiveJobs = activeJobs
		statusDirty = true
	}

	newPhase := taskStatusPhase(task, activeJobs)
	if newPhase != task.Status.Phase {
		task.Status.Phase = newPhase
		statusDirty = true
	}

	if statusDirty {
		if err := r.Status().Update(ctx, task); err != nil {
			log.Error(err, "Failed to update Task status")
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// recordJobCompletion updates history and counters once per terminal execution.
func (r *TaskReconciler) recordJobCompletion(task *kubetaskv1.Task, job *batchv1.Job, historyIndex map[string]int) bool {
	changed := false
	record := kubetaskv1.ExecutionRecord{
		JobName:   job.Name,
		StartTime: job.CreationTimestamp,
		StopTime:  metav1.Now(),
		Phase:     r.jobPhase(job),
	}

	idx, recorded := historyIndex[job.Name]
	if !recorded || !isTerminalExecutionRecord(task.Status.ExecutionHistory[idx]) {
		// Count execution outcomes, not the number of successful/failed Pod attempts.
		if record.Phase == kubetaskv1.TaskSucceeded {
			task.Status.Succeeded++
		} else {
			task.Status.Failed++
		}
		if recorded {
			task.Status.ExecutionHistory[idx] = record
		} else {
			task.Status.ExecutionHistory = append(task.Status.ExecutionHistory, record)
			historyIndex[job.Name] = len(task.Status.ExecutionHistory) - 1
		}
		changed = true
	}

	if job.Status.CompletionTime != nil {
		completionTime := &metav1.Time{Time: job.Status.CompletionTime.Time}
		if task.Status.LastCompletionTime == nil || !task.Status.LastCompletionTime.Equal(completionTime) {
			task.Status.LastCompletionTime = completionTime
			changed = true
		}
	}
	return changed
}

// jobTransitioned checks for a terminal Job condition. Pod counters include
// retry attempts and cannot determine whether the whole execution has finished.
func (r *TaskReconciler) jobTransitioned(job *batchv1.Job) bool {
	return jobConditionTrue(job, batchv1.JobComplete) || jobConditionTrue(job, batchv1.JobFailed)
}

func (r *TaskReconciler) jobPhase(job *batchv1.Job) kubetaskv1.TaskPhase {
	if jobConditionTrue(job, batchv1.JobComplete) {
		return kubetaskv1.TaskSucceeded
	}
	if jobConditionTrue(job, batchv1.JobFailed) {
		return kubetaskv1.TaskFailed
	}
	return kubetaskv1.TaskRunning
}

func jobConditionTrue(job *batchv1.Job, conditionType batchv1.JobConditionType) bool {
	for i := range job.Status.Conditions {
		condition := &job.Status.Conditions[i]
		if condition.Type == conditionType && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func isTerminalExecutionRecord(record kubetaskv1.ExecutionRecord) bool {
	return record.Phase == kubetaskv1.TaskSucceeded || record.Phase == kubetaskv1.TaskFailed
}

func taskStatusPhase(task *kubetaskv1.Task, activeJobs []string) kubetaskv1.TaskPhase {
	if len(activeJobs) > 0 {
		return kubetaskv1.TaskRunning
	}
	if task.Status.Succeeded > 0 {
		return kubetaskv1.TaskSucceeded
	}
	if task.Status.Failed > 0 {
		return kubetaskv1.TaskFailed
	}
	if task.Status.Phase == "" {
		return kubetaskv1.TaskPending
	}
	return task.Status.Phase
}

func taskManuallyTriggeredAfterCompletion(task *kubetaskv1.Task) bool {
	raw := task.Annotations["kubetask.io/last-trigger"]
	if raw == "" {
		return false
	}
	triggerTime, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return false
	}
	reference := task.Status.LastCompletionTime
	if reference == nil {
		reference = task.Status.LastStartTime
	}
	if reference == nil {
		return true
	}
	return triggerTime.After(reference.Time)
}

func (r *TaskReconciler) taskExecutionFinished(task *kubetaskv1.Task) bool {
	if taskManuallyTriggeredAfterCompletion(task) {
		return false
	}
	if task.Status.Phase != kubetaskv1.TaskSucceeded && task.Status.Phase != kubetaskv1.TaskFailed {
		return false
	}
	return task.Status.LastCompletionTime != nil || len(task.Status.ExecutionHistory) > 0
}

func activeJobsChanged(task *kubetaskv1.Task, current []string) bool {
	if len(task.Status.ActiveJobs) != len(current) {
		return true
	}
	for i := range task.Status.ActiveJobs {
		if task.Status.ActiveJobs[i] != current[i] {
			return true
		}
	}
	return false
}
