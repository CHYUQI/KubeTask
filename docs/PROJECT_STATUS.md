# KubeTask 项目状态

## 2026-12-02 前端中英文界面与液态玻璃语言切换

前端新增轻量中英文文案字典和响应式运行时切换，覆盖仪表盘、Task、Workflow、认证、日志、图表无障碍文本、表单校验及通用请求错误；未新增 i18n 依赖。语言偏好写入浏览器 localStorage，凭据仍只保存在页面内存。顶部品牌字、导航、页面标题和日期格式随语言即时更新，导航 WebGL 前景纹理在切换后重新绘制。

语言控件复用固定上游版本的 `GlassButton` 液态玻璃材质，固定悬浮于视口左下角并避让移动端安全区；控件显示目标语言缩写 `EN` / `ZH`，完整名称保留在提示与无障碍标签中。滚动页面时保持可用，右上角仅保留 API 认证入口。浏览器预览验证了中英文双向切换、刷新后语言保持、仪表盘、Workflow 列表与创建表单显示；预览视口为 648×927，未执行真实集群写操作。

按钮适配层增加 Pointer Capture，指针拖出按钮轮廓后仍持续驱动原有 WebGL 按压物理；跟踪范围扩展到按钮四周各一个短边高度，并同步扩大离屏绘制边界，避免阴影和高光被裁切。移动超过 6px 后抑制本次 click，避免拖动结束误触按钮；移动端使用 `touch-action: pan-y`，保留从按钮起手的纵向页面滚动。Tab 栏交互未修改。

禁用按钮的鼠标指针由 `wait` 修正为 `not-allowed`，避免 Token 输入为空时「应用 Token」按钮持续显示等待转圈；实际处理中状态仍通过禁用态阻止重复提交。

错误状态改为保存文案键、参数和原始错误对象，展示时再按当前语言翻译；切换语言后，已显示的表单校验和请求错误会同步更新。底层 API 不再导入界面文案字典，响应错误通过 `translationKey` 返回，供界面层格式化。

`npm test` 为 46/46 通过，新增拖动阈值、UI 契约、错误随语言切换、中英文键集合一致性、插值、英文单复数及日期格式检查；`npm run build` 通过。浏览器验证了拖动不误触、390px 视口无横向溢出、`touch-action: pan-y` 生效，以及 Workflow 校验错误在英文与中文间即时切换。本轮未运行 Go 后端测试，未执行真实集群写操作。

## 2026-11-16 Chart 与默认镜像标签更新到 v0.2.0

本次结果对应本地 HEAD `ff53aa1` 加当前工作区。Helm Chart 的 `version` 与 `appVersion` 更新为 `0.2.0`，默认 `image.tag` 更新为 `v0.2.0`；k3s 安装脚本、中英文 README、项目计划与 API 部署说明同步使用新标签。历史验收记录中的旧版本标签保持不变。

`helm lint ./charts/kubetask` 通过，仅有既有的 Chart icon 建议；默认模板渲染确认 Deployment 使用 `kubetask/controller:v0.2.0`，Chart 元数据为 `version: 0.2.0`、`appVersion: 0.2.0`。本次未构建或推送镜像，未执行 Helm 安装、真实集群部署、Go 构建或测试，因此不表示 v0.2.0 镜像已存在或真实部署验收已完成。

## 2026-11-09 Staticcheck 与圈复杂度优化

本次结果对应本地 HEAD `09636bc` 加本轮工作区。使用 Staticcheck 2026.2.2（v0.8.2）和 gocyclo v0.6.0 检查全部 68 个 Go 文件，包含测试、生成文件、e2e 标签及 Windows / 非 Windows 实现。Staticcheck 在 Windows / Linux 的默认与 e2e 四种构建配置下发现同一处 ST1001：`test/utils/utils.go` 的 Ginkgo 点导入。改为显式包名引用并移除原有豁免后，四配置合并诊断为 0。

按本轮选取的复杂度 > 15 阈值，拆分 5 个业务函数与 6 个测试函数的既有职责；最高复杂度从 29 降至 15，超阈值函数从 11 降至 0，平均值从 4.85 降至 4.67。保留 Workflow 两趟调度、Job 终态计数、配置优先级及原有测试场景与断言，没有据复杂度指标认定新的运行故障，也没有性能基准结论。前后分值、改动说明与复现命令见 [检查报告](STATIC_ANALYSIS.md)。

最终 Windows amd64 / Go 1.27.3 下完成格式化、编译、vet、controller-gen v0.21.0、生成后编译及 Kubernetes 1.35.0 envtest 的默认全量 Go 测试，使用 `-p 1`，全部通过。定制 golangci-lint v2.15.0 含 logcheck，`config verify` 和全仓库 `run` 通过，0 issues；最终 Staticcheck 和 gocyclo 阈值检查均返回 0，`git diff --check` 通过。生成的 CRD、RBAC、DeepCopy、PROJECT 和 Go 依赖无内容差异。

本轮范围为 Go 源码与配套记录；e2e 静态分析不等于执行 Kind e2e。未运行 Kind 套件、Token 自然过期慢测、前端验证、真实集群或通知渠道联合验收，既有验收边界保持原状态。

## 2026-11-07 MVP 范围收敛

本次结果对应本地 HEAD `2fbc626` 加本轮文档修改。根据维护者决定，从 MVP 未完成清单中移除 Task 生命周期 Events 和 Web Task 编辑表单；两项要求取消，不标记为已实现，也不自动顺延到后续版本。

- **Task 生命周期 Events**：`internal/controller/task_controller.go` 已通过 status 同步阶段、执行历史与累计成败次数，并记录日志；Task 详情和 SSE 日志提供现有查询入口。缺少专门的状态变更 Event 时间线影响排障便利性，不影响 Job 创建、状态推进或删除清理。现有 API 写操作 Events 审计继续保留，其用途与生命周期事件不同。
- **Web Task 编辑表单**：`internal/api/router.go` 与 `internal/api/handler/task_handler.go` 已提供 `PUT /api/v1/tasks/:name`，用于更新 spec、标签和注解；Web 当前提供创建、查看、触发、暂停、恢复与删除。取消表单会让仅使用界面的用户修改任务时需要转用 API，不影响现有调度与 API 更新能力。

本轮停止生命周期 Events 方案推进，仅调整计划范围；未修改 Controller、CRD、接口或前端实现。当前代码的 Kind 容器 E2E、P2.2/P2.3 真实部署及 MVP 非功能目标测量仍保留原有待验收状态，不能由本次范围调整视为通过。

验证范围为文档差异与本地链接检查；本轮未运行 Go、前端或真实集群测试。历史验收日期及证据保持原样。

## 2026-11-07 SMTP 告警与版本计划收尾

本次结果对应本地 HEAD `f841e74` 加当前工作区。中英文 README、计划书和 Agent 指南已同步 SMTP、邮件模板、Helm Secret 接入与独立企微转发脚本。节点实际 CPU/Mem 负载感知调度移至 v0.3.0 的 P3.2，v0.2.0 聚焦通知告警。SMTP 的 DATA 回执丢失时采用停止重发的策略，日志记录 `smtp_ack_unknown`。

Windows amd64、Go 1.27.3 下完成编译、vet、controller-gen、生成后编译与 Kubernetes 1.35.0 envtest 的默认全量测试，使用 `-p 1` 控制并行度，全部通过。通知模块的完整 race 检查通过。定制 golangci-lint v2.15.0 含 logcheck，`config verify` 和全仓库 `run` 通过，结果为 0 issues。为完成 lint，统一认证测试组常量、抽取 SSE 与租户审计断言，并规范相关字面量及格式。

Helm lint 与默认 / 双渠道 / SMTP 中继渲染通过，核对模板换行保留、收件人列表、Secret 引用和 ConfigMap 校验和更新。生成的 CRD、RBAC、DeepCopy 及 Go 依赖无内容差异。真实 SMTP 收件箱、企微群和真实集群部署仍待联合验收。

## 2026-11-07 调度计划与 SMTP 收工快照

按本次决定，将按节点实际 CPU/Mem 负载的资源感知调度移入 v0.3.0 的 P3.2。通知新增 SMTP 邮件、STARTTLS / 隐式 TLS、可选 AUTH PLAIN、多收件人、主题与正文模板及 Helm Secret 接入。Webhook 与邮件分别维护队列、去重和重试状态。改动保留在当前工作区。

配置包与通知包的完整测试通过，包含本地 SMTP 替身、TLS、暂时拒收重试、永久拒收、提交回执丢失、取消、证书验证、模板和现有 informer envtest。当前提供的 golangci-lint 二进制缺少 logcheck 插件；按用户收工要求停止定制二进制构建。

下次继续收尾。核对中英文路线图和计划书页尾的一致性，完成 Go 编译 / vet / 生成 / 再次编译 / 全量测试、通知 race、定制 lint 和 Helm 渲染检查，再记录最终结果。SMTP 与真实收件箱尚待联调。

## 2026-11-07 企微告警转发脚本

新增 [独立 Python 转发脚本](../deploy/wecom_relay.py)。脚本接收现有任务失败和超时 Webhook，转换为企业微信群机器人文本消息。企微返回 `errcode: 0` 后脚本才确认成功，限流和临时传输故障交由 KubeTask 重试。机器人 URL 从 `WECOM_WEBHOOK_URL` 读取。

在 Windows 上通过本机 HTTP 模拟验证消息格式、业务拒绝、限流、连接失败、重定向和长度限制，未向真实企微群发送。Go 编译、`vet`、生成及再次编译通过，生成物无差异。默认并行测试在链接阶段遇到内存不足，改用 Kubernetes 1.35.0 envtest 资产和 `go test -p 1 ./... -count=1` 串行复跑后全量通过。

## 2026-11-05 API 测试 lint 修复

API 测试共用请求路径、RBAC 动词、任务名和统计断言的常量。使用 golangci-lint v2.15.0 按 Linux 目标检查 `./internal/api/...`，`goconst` 报告 0 条问题。Windows 上的 Go 编译、`vet`、重新生成、再次编译及默认 Go 测试均通过。

## 2026-11-05 当前快照

本地 `main` 已在 `f00429f` 合入 SSE EOF 修复，保留 P2.2 的租户定位和实际 Pod 授权。复跑更新后的本地日志连接测试，跨认证超时、客户端取消和最后事件后自然 EOF 均通过。11-02 的真实 Pod 回归是修复分支的历史证据，未在合并快照上重跑。P2.2 与 P2.3 的完整部署验收仍待完成。

## 2026-11-05 合并前工作区复核

范围：Windows amd64。复核开始时本地 `main` 位于 `87446ff`，P2.2 实现尚未提交；收尾以本地 `f59d585` 及本次文档改动为准。后续各日期的记录保留当时的实现与验证范围。

| 范围 | 当前结论 |
| --- | --- |
| Task 与 P2.0/P2.1 | Task 调度、同端口 Web UI/API 与 Workflow DAG 已实现；界面支持 Workflow 创建，删除仍通过 API 或 kubectl。 |
| P2.2 | 当前工作区已接入 TokenReview、SubjectAccessReview、可选 Namespace 租户隔离、CI API Key 和 Events 审计；认证和隔离默认关闭。CRD 仍为集群级、名称全局唯一；旧资源不自动迁移。完整部署待验收。 |
| P2.3 | 全局失败/超时 Webhook MVP 已实现，默认关闭、尽力投递；真实集群验收及内置机器人、模板等后续功能仍待完成。 |
| 后续 | P2.4 的资源感知调度与 P3 的多集群、错峰等仍在规划；Job deadline 和 Cron 并发控制已有。 |

| 本次检查 | 结果 |
| --- | --- |
| Go 1.27.3 / controller-gen v0.21.0 / Kubernetes 1.35.0 envtest | 编译、vet、生成、再次编译、默认全量 `go test ./... -count=1` 全部通过；含真实本地 TokenReview/SAR、租户访问和 Job 落位、API Key 与 Events 测试。 |
| CRD 与生成物 | CRD、DeepCopy 和 RBAC 重新生成后与本地 HEAD 无内容差异；两个 Helm CRD 副本的 SHA-256 与生成清单一致。 |
| 前端（Node 24.17.0 / npm 11.13.0） | `npm test` 39/39；Vite 8.1.4 生产构建通过，Dashboard 8.77 kB、最大 renderer 分块 268.72 kB，未出现 500 kB 提示。 |
| Helm | lint 通过；默认和全功能模板渲染通过，核对认证/租户开关、ConfigMap 校验和、API Key 文件挂载、Webhook URL Secret 引用与相关 RBAC。 |
| 文档 | 全部 11 份受版本管理的 Markdown 已更新；本地链接/锚点、15 条业务路由和 `git diff --check` 通过。 |

**合并前的分支差异**：当时本地相对 `KubeTask/main` 领先 6 笔、落后 1 笔，缺少 `58fb3ed`（#3）。本地 `internal/api/handler/log_handler.go` 在 `follow=true` 且上游正常 EOF 时返回 `scanner.Err() == nil`，Gin 会继续调用扫描回调；远端改为返回 `false` 并记录了真实 Pod 回归。上表保留当时的文档复核结果，不把远端真实集群结果计入本地验证；后续合并与本地复验见 [SSE 修复记录](#2026-11-02-修复-pod-日志-sse-eof-空转)。

本次未重新运行浏览器、真实集群部署、镜像构建、Kind e2e 或 Token 自然过期慢测。完整 P2.2 部署检查见 [项目计划](../PROJECT_PLAN.md#p22-多租户与认证1-周)；P2.3 检查见 [Webhook 方案](../PROJECT_PLAN.md#全局通用-webhook-mvp2026-10-26-定案)。

## 2026-11-05 Helm 认证、租户隔离、API Key 与操作审计

- 基于本地 `main`、HEAD `87446ff` 与工作区已有的 RBAC 接入修改，按顺序完成 P2.2 的四项后续工作。Helm 增加 `auth.enabled`、`auth.audience`，开启时校验 audience；ConfigMap 变更触发 Pod 滚动更新，保留后端审查权限。
- 可选 `tenant-isolation-enabled` 从可信 ServiceAccount 身份取得 Namespace。API 以租户 RoleBinding 和 `kubetask.io/tenant` 标签限制 Task/Workflow 访问；跨租户返回 404，旧无标签资源不自动迁移。子 Task 继承归属，Job/Pod 使用租户 Namespace，日志检查实际 Pod。CRD 仍为集群级、名称全局唯一；默认关闭隔离。
- API Key 复用 Bearer、RBAC 与租户链路，通过 Secret 挂载摘要和 ServiceAccount UID 绑定。按请求读取文件，删除条目随文件更新撤销；删除或同名重建账号使旧 Key 失效。Chart 仅在配置 Key Secret 时增加后端 `serviceaccounts get`，无需读取 Kubernetes Secrets API。
- 开启认证后写操作自动生成 `events.k8s.io/v1` Event，包括 RBAC 拒绝；记录账号、动作、目标和 HTTP 状态，创建使用实际名称/UID，API Key 调用只记录 Key ID。Event 落调用者 Namespace，保留期由集群 TTL 决定；写失败不改变业务结果。生成的 manager-role 和 Chart 仅增加审计所需 `events create` 权限。
- Windows Go 1.27.3 下编译、vet、controller-gen v0.21.0、生成后编译通过；默认测试中两个包首次链接遇到 C 盘空间不足，改用 D 盘临时目录补跑通过，其余包在首次运行通过。复用本地 Kubernetes 1.35.0 envtest，覆盖租户 RoleBinding / 跨租户拒绝 / Workflow Job 落位、API Key 租户访问，以及成功与拒绝各落一条真实 Event。API Key 撤销及账号 UID 变化由单元测试验证。
- Helm lint、默认/全功能渲染及 `git diff --check` 通过；CRD、DeepCopy、PROJECT、go.mod/go.sum 无差异。未执行 ECS、真实集群部署或 Helm 安装，不含 Kind e2e 与自然过期慢测。本次启用方法及边界见 [API 文档](API.md#11-认证配置与路由接入)。

## 2026-11-02 修复 Pod 日志 SSE EOF 空转

- 日志扫描结束后终止 SSE 响应，避免 follow=true 在正常 EOF 后循环重读；实时输出、认证 context 与客户端取消路径保留。API 文档明确连接仅跟踪当前 Pod。
- 新增 `test/integration/log_stream_real.py`：在真实集群创建临时 ServiceAccount 和真实 Pod，用实际 token 校验历史日志两种 follow 模式与实时日志都自然 EOF；不使用 envtest 或注入 Job 状态。脚本需显式传入 manager 路径、可用 kubeconfig 和具有创建测试资源权限的 kubectl。
- 同一真实集群回归在修复前的 follow=true 请求上读取超时；修复后历史 follow=true 约 0.006 秒自然 EOF，实时流约 8.355 秒自然 EOF，跨过 3 秒认证窗口。保持终态连接时进程 CPU 从修复前 191.0% 降至 0.0%（3 秒采样）。原始集群快照和详细运行证据仅保留本地，不发布到仓库。
- Go 1.27.3 下编译、vet、controller-gen v0.21.0、生成后编译及 Kubernetes v1.35.0 envtest 的默认全量 Go 测试通过；生成物无内容变化，git diff --check 通过。默认 envtest 回归与上述真实 Pod 验收分别执行。本次未重复完整 webhook/token 场景矩阵、浏览器或 Helm 安装。

2026-11-05 合并复验（本地 `f59d585` 与远端 `58fb3ed`）：保留租户 Namespace、Job/Pod OwnerReference 和实际 `pods/log get` 授权。复用本地 SSE 连接测试，验证跨过认证超时后仍能接收日志、客户端取消能关闭上游、`follow=true` 收到最后事件后自然 EOF。真实集群脚本补齐临时 Task/Pod 日志 RBAC 及清理步骤；本轮只验证 Python 语法，未重跑真实集群。Windows 编译、vet、生成、生成后编译、Kubernetes 1.35.0 envtest 默认全量测试均通过，生成物无差异。

## 2026-11-01 业务 API 接入 RBAC

- 基于本地 `main`、HEAD `87446ff`，初始工作区干净。启动链在 `auth-enabled=true` 时顺序挂载身份认证与资源授权，全部 15 个业务接口使用已有 `ResourceAuthorizer` 检查调用者权限；关闭时保留匿名模式。只有有效 Token、没有相应角色的账号现在返回通用 403，审查失败返回通用 503。新增路由未登记权限时拒绝执行。
- 权限按现有 handler 的实际操作映射：更新/暂停/恢复要求目标 tasks get/update，Trigger 还要求 tasks/status update，统计/趋势要求 tasks list，Workflow 删除要求 get/delete。Task / Workflow 按集群级范围和 URL 名称审查；没有引入 Namespace 隔离或更改 CRD 语义。
- 日志先检查 Task get，确定 Pod 后、打开上游流前检查实际 Namespace/Pod 名的 pods/log get。认证和每个授权阶段分别使用至多三秒的子 context，不替换业务/SSE context；已建立的流不周期性重新审查。任务编辑及管理员角色模板补齐 status update；Helm controller role 补齐两类审查 create 权限，认证 values 仍未实现，外部 ServiceAccount 仍需管理员授权。
- 复用已有启动、路由、日志连接与真实 Token envtest 测试：验证全部路由拒绝未授权调用者、Trigger 拒绝时未修改 Task、日志检查实际 Pod 且能超过三秒持续接收事件；本地 Kubernetes 验证无角色为 403，绑定只读 ClusterRole 后读取任务/工作流/统计为 200、创建/删除/触发为 403，审查客户端缺少 SubjectAccessReview 权限为 503。
- 最终 Windows Go 1.27.3 下按顺序完成编译、vet、controller-gen v0.21.0、生成后编译和绝对 Kubernetes 1.35.0 envtest 路径的默认全量测试，全部通过；生成物和 go.mod/go.sum 无差异。`helm lint ./charts/kubetask` 与 `git diff --check` 通过。未运行 Kind e2e、Token 自然过期慢测、真实集群或 Helm 安装验收；本轮无前端修改，未重复前端验证。
- API 权限表、角色绑定示例、中英文 README、计划书和 Agent 指南已同步。此前日期的“尚未接入授权”记录保留其历史快照含义，当前状态以上述本轮记录为准。Namespace 隔离、API Key、审计仍待后续推进。

## 2026-10-28 Webhook MVP 提交前复核

- 复核通知观察、终态分类、队列/去重/重试、取消、配置脱敏与 Helm Secret 接入，未发现阻塞提交的问题；实现范围与 2026-10-26 定案一致。
- Linux / Go 1.27.3 / envtest Kubernetes 1.35.0 下重新运行编译、vet、默认全量测试及通知/配置包 race 检查，全部通过；`git diff --check` 通过，CRD/RBAC/DeepCopy 与 go.sum 无变化。
- 本次未重复镜像构建、真实 Pod 或 Helm 安装，真实集群验收仍待完成；提交到独立功能分支，不表示已发布。

## 2026-10-26 全局通用 Webhook MVP

- 基于 HEAD `bc442e9` 加本轮工作区，实现单地址、固定 JSON 的 Task 执行失败/超时通知。审核后的设计、协议、配置与真实集群待验收步骤直接写入 [PROJECT_PLAN.md 的 P2.3](../PROJECT_PLAN.md#全局通用-webhook-mvp2026-10-26-定案)，未新建设计文档。
- `internal/notification` 独立观察 Job informer，校验 controller OwnerReference；仅 JobFailed=True 生成事件，DeadlineExceeded 分类为 task.timeout。Workflow 子任务附带可获取的工作流与节点上下文；不修改 Task / Workflow CRD、Reconcile、执行历史和 HTTP 业务路由。
- 使用 128 条等待队列、2 个 worker、按 Job UID 派生的 eventId 去重；已完成记录最多 4096 条、24 小时。默认每次 HTTP 请求超时 5 秒，最多额外重试三次，退避 1/2/4 秒。2xx 成功，网络错误/超时/429/5xx 重试，其他 4xx 与 3xx 停止，不跟随重定向。
- 首次同步跳过既有失败；重启不补发历史。队列满、进程关闭、观察前资源被清理或重试耗尽时可能丢失；响应丢失、记录淘汰等情况下可能重复，接收方需按 eventId 去重。模块随 Manager Leader Election 启停，关闭时取消在途请求与退避。
- 默认关闭；新增 webhook-enabled/url/timeout/max-retries 的 YAML / 环境变量配置及参数校验。URL 错误和网络错误不回显完整地址；Helm 通过已有 Secret 的 secretKeyRef 注入 URL，不代建 Secret、不增加 Secret API 权限。中英文 README 与 AGENTS.md 同步了使用方法及运行边界；Chart/image 默认标签仍为 v0.1.0，部署需使用新构建镜像。
- 本次环境为 Linux amd64、Go 1.27.3、controller-gen v0.21.0、envtest Kubernetes 1.35.0、Helm v3.19.0。Go 编译 / vet / controller-gen / 生成后编译 / 默认全量测试通过，生成物无差异；通知和配置包 race 检查通过；含 logcheck 的 golangci-lint v2.15.0 检查为 0 issues。go mod tidy 仅将已存在的 logr v1.4.3 标为直接依赖，无版本升级、go.sum 无变化。
- 单元测试覆盖失败/超时/Pod 重试识别、UTF-8 消息截断、Task UID 匹配与删除降级、并发去重、队列容量/缓存淘汰、HTTP 稳定内容/重试/拒绝/超时/取消及 URL 脱敏。真实 Manager + informer 的 envtest 验证首次同步基线、实时失败、暂停的 Workflow 子任务上下文以及重启不补发；Job 状态由测试注入，未执行真实 Pod。
- Helm lint 和默认关闭、Secret 名称/key 引用、零重试值、缺少 Secret 名称时拒绝渲染检查通过；未执行真实集群/Pod、镜像构建或 Helm 安装验收。本次无前端改动，未重复前端构建；默认 Go 测试不含 Kind e2e 与 Token 自然过期慢测。

## 2026-10-25 资源授权校验器基础

- 基于本地 `main`、HEAD `bc442e9` 开始，初始工作区干净。本轮新增 `internal/auth/authorization.go` 与对应单元测试：`ResourceAuthorizer` 接收已认证的完整 `UserInfo` 和实际资源操作属性，调用 Kubernetes `SubjectAccessReview`；保留用户名、UID、Groups、Extra，以及 Namespace、Group、Version、Resource、Subresource、Name、Verb 等属性，不从 ServiceAccount 所属 Namespace 推导资源范围。
- 明确允许返回成功，明确拒绝或无决定且无错误返回 `ErrForbidden`；API 调用失败、空响应、矛盾结果或无决定且存在 EvaluationError 返回 `ErrAuthorizationUnavailable`，底层调用错误支持 `errors.Is`。按 Kubernetes API 定义，EvaluationError 可以与有效授权决定并存；不透传审查结果中的 Reason / EvaluationError。缺失身份复用 `ErrUnauthenticated`，缺失 resource / verb 提前拒绝审查。
- 新增六组单元测试，覆盖完整身份与资源属性、集群级 Task、status 子资源、指定 Namespace 的 Pod 日志、允许/拒绝/无决定/部分评估错误、输入缺失、调用失败、空响应及 context 超时。新测试使用 SubjectAccessReview 替身，尚未用该组件完成真实 RBAC 联调。
- Go 1.27.3 下顺序执行 `go build ./...`、`go vet ./...`、controller-gen v0.21.0、生成后编译及设置绝对 Kubernetes 1.35.0 envtest 路径的 `go test ./... -count=1`，全部通过；生成物无内容差异，最终 `git diff --check` 通过。默认测试仍不包含 Kind e2e 和 Token 自然过期慢测。
- 此组件尚未接入 HTTP 中间件、路由或启动配置，现有 API 仍仅验证身份，未开始按调用者权限拒绝资源操作。未修改 CRD、部署权限或前端；Namespace 隔离、API Key、审计仍待后续独立推进。

## 2026-10-24 品牌字号比例调整

- 参考 [Apple HIG Typography](https://developer.apple.com/design/human-interface-guidelines/typography) 关于可读性、字号/字重层级和系统字体的原则，将 KubeTask 品牌字号由 20px 调整为 1.75rem（默认 28px），600px 以下为 1.5rem（默认 24px）；字重统一为 600，行高 1.2，字距 -0.025em。具体数值是当前 Web 布局的适配选择，并非 Apple 对网页品牌字的规定值。Tab 及页面原有字号保持不变。
- 生产构建通过；只读预览确认品牌实际为 28px/600，与导航并排显示正常。未重复完整测试，未操作集群。
- 后续按用户反馈修正品牌字观感：改用 `system-ui` 优先的系统字体栈、700 字重和自然字距，取消负字距；保留 28px/窄屏 24px 尺寸。仅作用于品牌字，不引入字体文件。新快照构建及预览确认通过，上一条 600 字重为调整前记录。

## 2026-10-24 顶部导航常驻

- 顶部工具栏改为 sticky，滚动时保留 Tab、品牌及认证入口；顶部间距适配安全区域，使用与页面一致的纯色遮挡层防止内容与导航文字重叠。沿用原版玻璃效果和拖动逻辑，未增加滚动监听或动画。
- 生产构建通过；隔离只读预览中页面滚动约 201px 后工具栏仍位于视口顶部 16px，视觉确认无文字重叠。此项仅为 CSS 调整，未重复完整测试；未执行集群操作。预览数据为 fixture。
- 后续按用户要求将纯色遮挡改为上游 Progressive Blur 风格：沿用固定版本 `build-progressive-blur.ts` 的 4px 模糊与 80% 白色染色，将 shader 的 smoothstep 透明度曲线分段映射为 CSS 蒙版，下方 40px 平滑淡出；覆盖视口宽度，保留导航区域遮挡。此处为 DOM 背景适配，并非直接运行上游 wallpaper WebGL 示例，未恢复完整演示模块或增加依赖/滚动监听。渐变仅用于本次明确指定的遮挡层。构建通过，浏览器确认蒙版与 `blur(4px)` 实际生效。

## 2026-10-23 CI lint 规则修正

- 基于 HEAD `55752a3` 加当前工作区，处理用户提供的 golangci-lint v2.15.0 CI 日志（goconst 50 项、modernize 12 项）。保留本文既有未提交记录，不修改前端。
- 重复 JSON 键、错误文本及测试夹具字符串提取为包内常量，保持字符串原值；测试常量留在 `_test.go`。应用 Go 1.27 的结构体嵌入字段简写、`errors.AsType` 与 `new(expr)`，删除被替代的测试指针辅助函数及多余导入；不改变 API 结构、CRD 或调度语义，不关闭 lint 规则。
- Windows envtest 的句柄延迟关闭显式忽略清理错误，保留原有尽力清理行为，使本地主机也可检查 errcheck。
- 最终 Linux 目标完整检查通过：`GOOS=linux` 下运行含 logcheck 的 golangci-lint v2.15.0，设置 `--max-same-issues 0 --max-issues-per-linter 0 --timeout 5m`，结果 **0 issues**。本机仍为 Windows，该结果不等同于远端 Ubuntu Actions 已执行；按用户要求不再重复 Windows lint。
- 最后一次代码修改后的完整 Go 流水线通过：编译、vet、controller-gen、生成后编译、设置绝对 envtest 路径的 `go test ./... -count=1`。生成物无内容差异，`git diff --check` 通过；未运行 Kind e2e、自然过期慢测或真实集群验收。结果对应上述 HEAD 加本轮未提交工作区。

## 2026-10-22 图片背景折射预览（已撤回）

- 后续按用户要求撤回图片测试，恢复原有 `#f5f5f7` 纯色背景；删除图片、测试模块、样式与滚动重绘逻辑，保留此前原版容器与导航文字修正。以下为撤回前的测试记录。
- 按用户要求添加约 170 KB 的 Picsum 随机背景照片，以 `?glass-test=1` 显式启用。容器与导航使用视口位置对齐的图片裁片作为上游 wallpaper 纹理；沿用原版 shader，不改上游光学参数。页面背景与纹理同时加 42% 白色底色维持可读性，保留已有 0.22 容器输出透明度。
- 只有测试模式才启用位置相关缓存、滚动/视口变化后的重绘。删除参数并刷新即退出，普通模式不请求该图片。仍不捕获底层 HTML，普通按钮未接入图片采样。
- 生产构建与隔离只读预览的视觉确认通过，检查中无捕获警告/错误；未重复完整测试。预览保留在 `http://127.0.0.1:18080/?glass-test=1#/`，数据仍是展示用 fixture。

## 2026-10-22 原版容器折射与导航文字修正

- 重新核对固定提交的上游实现，撤掉中间尝试的自定义边缘 shader 与 Tab 按下态容器。恢复 `sc-card-0` 原版折射、默认高光/外阴影及无内阴影配置；维持 0.22 主体透明度、静态缓存与饼图圆角。纯色采样背景缺乏可见形变，当前仍不捕获或折射任意底层 HTML。
- 导航此前清空上游文字并叠加 DOM 文字，导致文字不参与折射。现将标签保留在上游前景纹理与指示器 CombinedBackdrop 内，透明输出补充文字绘制；语义链接继续提供键盘操作、无障碍名称与失效回退。几何重建时补齐有界的初始化预热帧。
- 9 项针对性材质/输出/导航检查、生产构建通过；只读预览确认容器边缘、首次加载文字及导航拖动/释放，检查中无捕获警告或错误。按用户要求未重复完整前后端流水线。18080 仍为隔离只读展示数据，未操作 Kubernetes。详情见 [集成记录](../web/LIQUID_GLASS.md#original-container-optics-and-navigation-text-2026-10-22)。

## 2026-10-22 重启后视觉复验及容器透明度

- 重启后浏览器检查工具恢复。已确认图表、图例开关、键盘数据提示、按钮按压/释放和拖动后的恢复；认证弹层正常尺寸不裁剪阴影，320×340 下内容可滚动（滚动量 42px），320px 页面无横向溢出。此前工具失败的记录保留为历史快照。
- 按用户要求增强全站容器透明度：上游卡片表面原本为透明，但适配器输出了不透明的采样背景；现仅把容器主体的预乘 RGB/alpha 缩放至 0.22，保留文字及原版高光/阴影。弹层用更强的半透明底色和局部背景模糊维持可读性，未修改上游源码、按钮或导航输出。可透出真实 DOM，但不宣称对底层 HTML 做 WebGL 折射。
- 按“无需过多检测”的要求，仅运行两个透明输出针对性检查、生产构建和一页视觉确认，均通过；不把前一快照的 37 项完整回归写作此次全部复跑。18080 为保留用于审阅的隔离只读预览，拒绝非 GET，不代表真实集群数据。实现说明见 [容器透明度记录](../web/LIQUID_GLASS.md#container-translucency-2026-10-22)。

## 2026-10-22 前端产物瘦身与按钮阴影修正

本次对应 HEAD `8768a98` 加当前未提交工作区；保留并行出现的 Go 认证、日志、lint 工具及其他工作区修改。本次只改前端和相关文档。

- 主页趋势和类型占比改用原生 SVG，保留数据提示、图例开关、键盘查看与响应式布局。卸载 ECharts、zrender 及两个嵌套 tslib 包，无新增依赖。构建模块数 729→143，Dashboard 分块 537.08kB→**8.614kB**（gzip 3.816kB），已无 >500kB 分块提示。最终全部 JS/CSS 产物合计 **546,319 字节**（逐文件 gzip 测量 **178,433 字节**）；相对上一轮构建表约 1,072.78kB，原始资源约减少 **49%**。该比较不含 HTML、public 和许可证，不等于实测加载时间或 FPS。
- 确认认证表单 `overflow: clip` 和弹层始终滚动裁剪了按钮阴影，改为按实际正常流内容高度判断滚动，装饰画布不参与高度判断。捕获的触摸/笔拖动超出按钮时限制输入坐标，避免上游形变超出预留绘制区。回归测试覆盖远距离拖动、非中心按压、分数宽度和回弹；未改上游阴影/弹簧参数或源码。
- 按钮复用模板、跳过无变化布局，并清理热更新监听器、渲染器及卸载画布。日志复用不可变记录与未变化行，查询复用正则，修复 `<`、`&` 等原文字符高亮；不截断日志或改变 SSE。任务列表重试前清除旧连接错误，恢复连接后允许显示返回列表。
- 前端测试 **37/37**、生产构建、`npm ls --depth=0` 和 `git diff --check` 通过。当前工作区完整 Windows Go 流水线（build、vet、controller-gen、生成后 build、绝对 envtest 路径的默认全部测试）通过，生成物无内容差异；该 Go 结果包含既有后端修改，并非本次更改这些实现。
- 浏览器和 Windows UI 检查入口均因系统路径缺失而初始化失败。本次没有完成按压视觉、弹层滚动及真实集群复验，不将几何测试写作截图验收。剩余主要体积是按需加载的原版 WebGL 渲染器（268.72kB）；保留其实现以满足原组件要求。当前日志仍保留完整 DOM 行，极长日志的窗口化渲染可作为后续优化，但本次不丢弃记录。
- 细节、测量口径与限制见 [集成记录](../web/LIQUID_GLASS.md#bundle-reduction-and-clipped-button-shadows-2026-10-22)；当前技术栈已同步至前端、中英文 README、AGENTS 和计划书，历史验收段落保持原日期与数值。

## 2026-10-22 CI linter 与 Go 1.27 兼容修正

- 用户提供的 GitHub Actions 日志显示：Go 1.27.3 下执行 `make lint`，v2.11.4 的类型检查器读取标准库导出数据失败（`export data version 5 is greater than maximum supported version 2`）。该错误发生在标准库导入阶段，无法通过 gofmt 修复。
- `Makefile` 与 `.custom-gcl.yml` 的 golangci-lint 版本统一从 v2.11.4 升至 v2.15.0，保留 logcheck 插件及现有检查规则。官方从 v2.13.0 起支持 Go 1.27，见 [发布记录](https://github.com/golangci/golangci-lint/blob/main/CHANGELOG.md)。本次未修改业务 Go 源码，保留工作区既有格式和前端修改。
- 当前 Windows 工作区完整 Go 验证流水线通过：`go build ./...`、`go vet ./...`、controller-gen、生成后编译，以及使用绝对 envtest 资源路径的 `go test ./... -count=1`；生成物无内容差异。结果对应本地 HEAD `8768a98` 加当前未提交工作区，不代表远端 CI 已通过。
- 使用 Go 1.27.3 构建 v2.15.0 及含 logcheck 的自定义二进制成功，`config verify` 通过。Windows 下 `run --timeout 5m` 已无标准库 typecheck 错误，但仍未通过 lint：50 项 goconst、12 项 modernize、3 项 Windows 专属 errcheck，共 65 项；本轮只修复工具兼容问题，不批量改写业务及测试源码，也不关闭规则掩盖结果。
- 随后在同一 Windows 主机设置 `GOOS=linux` 运行该自定义 linter，完成并报告 **62 项**（goconst 50、modernize 12），无原 typecheck 错误；该检查选择 Linux 构建文件，不能替代 Ubuntu GitHub Actions 实跑。完整 lint 仍未通过，推送格式修改或仅更新工具版本均不足以让该检查变绿。

最新源码整理记录见 [2026-10-22 前端文件精简](#2026-10-22-前端文件精简)。

## 2026-10-22 前端文件精简

对应本地 HEAD `8768a98` 加当前工作区；本次只整理前端文件与文档，保留既有 Go 认证和日志相关修改。

- 从业务源码及测试出发解析导入关系，删除 25 个未被依赖的上游演示/辅助模块；vendor 从 105 个文件降至 80 个。正在使用的渲染器、导航、按钮、卡片及传递依赖保留，保留源码无内容修改，固定提交和许可证副本保留。裁剪范围见 [来源记录](../web/src/vendor/liquid-glass-webgl/UPSTREAM.md)。
- 删除两个未使用的 Vue/Vite 模板 SVG；弹层、选择器、玻璃容器样式按原顺序合并为 `controls.css`，样式文件从 7 个减至 5 个。逐规则比较确认仅空白和新增分段注释有差异；业务组件及独立测试不合并。
- 净减少 **29 个文件**，删除的未使用源码和图标合计 261,510 字节（约 255KiB，不计文档变化）。未使用模块原本已被构建排除，因此不将目录精简视为运行性能或产物体积提升；未添加依赖。
- `npm test` **31/31**、`npm run build` 通过；Dashboard 537.08kB 的既有分块提示保留。`git diff --check` 通过，package.json/lockfile 无变化。本次未进行新的浏览器或真实集群验收，CSS 规则比较、测试和构建仅证明本次整理的静态及回归边界。
- 当前工作区的完整 Windows Go 流水线也通过：Go 1.27.3 编译、vet、controller-gen、生成后编译，以及设置绝对 envtest 路径的默认全部测试；生成物无内容差异。该结果包含工作区既有后端修改，未由本次前端整理改动这些实现。
- 维护说明已同步至 [前端 README](../web/README.md#源码组织) 与 [集成记录](../web/LIQUID_GLASS.md#source-cleanup-2026-10-22)。

## 2026-10-20 项目核对（历史快照）

核对日期：2026-10-20（Asia/Shanghai）。基于当时的本地 `main`、HEAD `468da87` 和未提交工作区；不代表当前状态。此处保留原核对结果及后续追加的注记。

最新前端收尾记录见 [2026-10-21 全站玻璃容器与交付收尾](#2026-10-21-全站玻璃容器与交付收尾)。以下各日期记录对应当时快照，保留原验证边界。

当前 Go 基线为 **1.27.3**；升级与验证见 [2026-10-22 Go 版本升级](#2026-10-22-go-版本升级)。

### 当时的实现进度

| 范围 | 当前状态 | 代码依据 |
| --- | --- | --- |
| Task 核心 | 已实现 Cron / OneTime / Delay、Job 状态同步、重试参数、deadline、TTL、Cron 并发、暂停/恢复、trigger、历史与清理 | `api/v1/task_types.go`、`internal/controller/task_controller.go` |
| P2.0 同端口交付 | Gin 托管 Vue 静态文件与 API；Dockerfile 内构建前端 | `internal/api/webui.go`、`Dockerfile` |
| P2.1 Workflow | 扁平 DAG、模板/内联规格、依赖/失败分支、maxParallel、子 Task、状态与删除清理 | `api/v1/workflow_types.go`、`internal/workflow/dag.go`、`internal/controller/workflow_controller.go` |
| Workflow API / UI | 创建/列表/详情/删除；DAG、筛选、刷新、子 Task/日志跳转；无编辑或重跑 API | `internal/api/router.go`、`internal/api/handler/workflow_*`、`web/src/pages/Workflow*` |
| P2.2 身份认证 | 可选 ServiceAccount TokenReview；显式认证 Flag / 环境变量 / YAML；默认关闭 | `internal/auth/`、`internal/api/middleware/auth.go`、`internal/config/config.go`、`cmd/main.go` |
| P2.2 前端接入 | 内存 Token 设置/清除；普通 API 与 fetch SSE 使用 Authorization；旧请求取消与错误提示 | `web/src/api/{auth,http,index,logs}.js`、`AuthenticationPanel.vue` |
| P2.2 未完成 | 调用者 RBAC 资源授权、Namespace 隔离、API Key、操作审计 | 当前只挂载认证中间件，无资源授权层 |
| P2.3 | 全局 Webhook MVP 已实现；机器人渠道、模板与 Workflow 汇总待实现，真实集群待验收 | `internal/notification/`、配置与 Helm；详见 2026-10-26 记录 |
| P2.4 | 资源感知调度待实现；Job deadline 与 Cron 并发策略已有 | Controller 与计划书对照 |
| P3 | 多集群、错峰预测、业务指标/Grafana、Serverless 为规划 | 当前无对应执行模块；clusterName / database 配置仅预留 |

### 当时的检查结果

环境：Windows amd64，Go 1.25.7、controller-gen v0.21.0、Node 24.17.0、npm 11.13.0；envtest Kubernetes 1.35.0。前端依赖以 `web/package-lock.json` 为准，本次 Vite 构建输出版本为 8.1.4。

| 检查 | 结果 |
| --- | --- |
| `go build ./...` | 通过 |
| `go vet ./...` | 通过 |
| controller-gen object / RBAC / CRD（AGENTS.md Windows module 路径） | 通过，生成物无内容差异 |
| 生成后 `go build ./...` | 通过 |
| 设置绝对 `KUBEBUILDER_ASSETS` 后 `go test ./... -count=1` | 全部默认套件通过，包含真实本地 TokenRequest/TokenReview、Controller / Handler envtest 与日志连接测试 |
| `npm test`（web/） | 16/16 通过：10 个认证/SSE 测试，6 个 DAG 布局测试 |
| `npm run build`（web/） | 最终复验通过；Dashboard chunk 约 540 kB，保留 >500 kB 提示 |
| `helm lint ./charts/kubetask` | 通过，仅建议配置 Chart icon |
| Chart CRD 与 config/crd/bases 对照 | 两个 YAML 文件 SHA-256 一致 |
| Markdown 本地链接、业务路由与文档清单、`git diff --check` | 通过 |

首次前端构建时，`style.css` 引用的 `styles/pages.css` 和 `styles/responsive.css` 尚未齐备；检查期间文件补齐后构建通过。本次仅更新文档，保留工作区中的认证和界面源码修改。

默认 Go 测试不包含 `//go:build e2e` 的 Kind 套件；未开启 `KUBETASK_TEST_TOKEN_EXPIRY=true` 的自然过期慢测。本次没有运行真实集群、浏览器、Docker 镜像构建或 Helm 安装验收。已有真实 Pod / 日志证据见 [2026-10-13 minikube 验收](P2.1_VERIFICATION.md)，前端认证的历史浏览器验收见 [P2.2 记录](P2.2_FRONTEND_AUTH_VERIFICATION.md)。

### 当时的配置与运行边界

- `router.go` 注册 15 个 `/api/v1` 业务路由和公开 `/healthz`。Manager 探针默认 `:8081`，Metrics 默认 TLS `:8443`，不在业务 `/api/v1` 下。
- Task / Workflow 是 Cluster-scoped，Job 固定在 `default`；ServiceAccount namespace 不提供租户隔离。
- TokenReview 只确认身份；业务操作仍使用后端 Kubernetes 身份。UI 的 403 处理不代表资源授权已经实现。
- 开启认证需要后端身份有 TokenReview create 权限。当前 Helm values / ConfigMap 未提供认证配置项，Chart controller role 和生成的 `config/rbac/role.yaml` 未包含该权限；需显式配置并补独立授权，步骤见 [API 文档](API.md#11-认证配置与路由接入)。不补权限时，携带格式正确 Token 的请求进入审查后返回 503。该边界由部署模板、认证代码及权限不足的 envtest 用例支持，未在 Helm 部署中复验。
- 普通配置为环境变量 > YAML > 默认值，只有显式认证 Flag 额外覆盖环境变量。Metrics/Leader/Probe 的三个旧 Flag 仅注册，未绑定配置加载器。
- 未开启认证且无法加载 Kubernetes 配置时为 Standalone，仅 `/healthz` 为 200，其余请求为 503，不挂载 Web UI 或 Manager 探针。配置可加载但集群不可达时，不保证降级。
- Job Controller 负责 Pod 重试；KubeTask 根据 Job 终态记执行结果，不实现独立指数退避。历史最多 10 条，TTL 清理 Job/Pod 后日志接口不能恢复其内容。
- Workflow 子 Task 进入 Task 列表/统计/趋势是预期行为；spec、suspend/resume、trigger 的既有取舍按 [AGENTS.md](../AGENTS.md) 保留。

### 当时的文档同步

已核对并更新全部 8 份既有 Markdown 文档：中英文 README、PROJECT_PLAN、AGENTS、web/README、API、P2.1 与 P2.2 验收记录，并新增本文。

本轮修正文档中的旧目录、未完成勾选、配置优先级、探针端口、重试归属、认证进度与部署前提；移除重复的过时 Go 数据模型，保留历史验收原日期与证据。未改 CRD 语义、后端接口或 Controller 行为。

## 2026-10-20 前端排版复验

以下为后续 UI 调整后的工作区快照，补充上述文档核对阶段的记录：

- 依据 Apple HIG 的层级、对齐、分组和渐进展示原则，统一页面标题与操作、创建表单、工作流摘要、列表和日志工具栏；保留指定仓库的 WebGL 导航与按钮组件、纯色界面及无宣传标语要求。
- Workflow 创建入口已接入现有创建 API；前端测试为 **18/18**，包括新增的 Workflow 创建请求与失败处理测试。`npm run build` 通过，Dashboard 分块约 537 kB 的体积提示仍保留。
- 顺序运行 `go build ./...`、`go vet ./...`、controller-gen、生成后编译及设置绝对 envtest 路径的 `go test ./... -count=1`，全部通过；生成物无内容差异。
- 浏览器检查使用临时本地测试数据，检查 1280、390、320 像素宽度、创建页折叠选项、详情“更多”菜单与 Escape、列表、详情及日志工具栏；320 像素任务列表和详情页无页面横向溢出。未执行真实 Kubernetes 集群创建验收，临时数据服务不属于交付内容。
- 完整前端备份与来源说明见 [Liquid Glass 集成记录](../web/LIQUID_GLASS.md)。本次未改变后端语义，保留工作区既有认证、SSE 和其他文档修改。

## 2026-10-21 前端轻量性能优化

- 导航仅渲染可见栏及阴影，逻辑画布高度从 208 降至 112；同宽度、同 DPR 下画布像素面积减少约 46%。保留上游材质、透明效果和交互动画，未修改 vendored 源码。
- 导航与按钮在尺寸未变时跳过重复 resize；按钮仅在尺寸或色调变化时重建材质，Tab 切换仅使指示器分组缓存失效。软件渲染环境的材质 DPR 上限为 1.5，硬件渲染仍为 2，文字继续由 DOM 显示。
- `npm test` **21/21**、`npm run build` 通过；新增测试确认裁剪后材质和背板阴影仍在画布范围内。构建仍保留 Dashboard 分块超过 500 kB 的提示。
- 当前快照的 Windows Go 流水线（编译、vet、controller-gen、生成后编译、默认全部测试）通过；生成物无内容差异。
- 浏览器检查确认材质正常显示、拖动可切换至 Workflow、创建页可打开；未连接后端，未执行真实集群操作。本次未量化测量 FPS，不将画布面积降幅等同于帧率提升。

## 2026-10-21 玻璃按钮接入修正

- 全站 `GlassButton` 直接使用既有固定版本的上游按钮配置、文字光栅化、阴影和按压/拖动弹簧。移除按钮额外的 CSS 明暗滤镜、伪元素背板、透明度与阴影覆盖；按上游几何计算阴影留白。
- 多个按钮共享一个上游 WebGL 渲染器，跨页保留资源；只在原渲染器请求新帧时更新展示画布。透明输出适配保留原 RGB 绘制，避免整块不透明背景遮住弹层文字；新增测试防止阴影透明度被平方、加法高光出现黑边。
- 前端测试 **25/25** 与生产构建通过；Dashboard 约 537 kB 分块提示仍保留。浏览器检查了创建页按钮、跨页加载及认证弹层禁用按钮；未执行真实集群写操作。实现边界详见 [集成记录](../web/LIQUID_GLASS.md#button-rendering-correction-2026-10-21)。
- 本次 Windows Go 完整流水线再次通过，生成物无内容差异；浏览器 Enter / Space 激活、Escape 关闭及透明弹层绘制正常。

## 2026-10-21 原版 Tab 底板与菜单组件接入

- 按最新要求恢复原版 Tab 底板：保留上游 `tabs3` 分组和按压/拖动变换，撤掉固定背板覆盖和 CSS 背板；透明画布高度调为 160，容纳展开阴影。主页移除“创建任务”，标题操作仅保留刷新。
- 原仓库的菜单为 React/Radix；当前 Vue 项目接入 Reka UI 2.11.0，按仓库 dropdown-menu / popover / select 的结构和样式做 Vue 移植。Task“更多”、认证弹层和所有 BaseSelect 均使用库的 Portal、焦点、键盘、关闭及碰撞避让逻辑，空字符串“全部”筛选语义不变。不是直接运行原版 React 组件，未引入 React 运行时。
- `npm test` **25/25**、生产构建及 Windows Go 完整流水线通过；生成物无内容差异。浏览器验证了主页、Tab 拖动、选择菜单和 Cron 字段联动、筛选恢复、认证焦点和 Escape、“更多”的方向键/End/Escape。菜单详情和筛选用隔离的只读临时数据验证，未执行 Kubernetes 写操作；详见 [集成记录](../web/LIQUID_GLASS.md#original-tab-backing-and-popup-primitives-2026-10-21)。

## 2026-10-21 移除弹层组件框架

- 按最新要求卸载 Reka UI 及其带入的 18 个依赖包，源码、package.json 和 lockfile 不再引用该库；未引入替代框架。上一节保留为历史快照，当前实现以本节为准。
- BaseSelect 改用原生 HTML select，保留标签、禁用状态、描述提示、change 事件及空字符串“全部”筛选值；展开菜单与键盘操作由浏览器提供。“更多”和认证弹层共用轻量 Vue PopupPanel，保留方向键、Escape、外部关闭、焦点返回及视口边界定位。原有 WebGL 按钮和 Tab 未修改。
- 当前快照 `npm test` **25/25**、生产构建以及 Windows Go 完整流水线通过，生成物无内容差异；既有 Dashboard 大分块提示保留。浏览器检查覆盖原生选择键盘操作与 Cron 字段联动、“全部”筛选恢复、“更多”键盘及外部关闭、认证输入焦点与 Escape 返回，以及 320 像素弹层边界。菜单/筛选使用隔离只读数据，未执行 Kubernetes 写操作；详见 [集成记录](../web/LIQUID_GLASS.md#remove-the-popup-framework-2026-10-21)。

## 2026-10-21 看板玻璃容器与缓存整理

- 六张统计卡、两个图表卡及断连/错误提示改用固定版本上游 `buildScrollContainer` 的卡片材质，保留其 32px 圆角、折射、高光和阴影；Vue 仅适配布局尺寸和语义内容。静态卡片共用独立的按需 WebGL 渲染器，避免按钮动画重绘大卡片，离开看板后释放资源；未引入新包。
- `npm test` **27/27**、生产构建和 Windows Go 完整流水线通过，生成物无内容差异。浏览器检查了八张材质、两张图表、刷新、统计筛选跳转、跨页重新挂载、断连状态七张材质及 320 像素无横向溢出。图表使用隔离只读测试数据，未执行 Kubernetes 写操作；Dashboard 约 541kB 的既有分块提示保留。
- `npm prune` 确认无冗余依赖；`npm cache verify` 回收无效内容并压缩索引，实测 npm 缓存净减少 **1,127,235,443 字节（约 1.05GiB）**。三个 SSR 材质测试服务器关闭不需要的客户端预构建，复测未再产生 Vite 临时目录。
- 旧 Vite 缓存目录删除被工具自动审批拦截，仅返回策略阻止，未提供具体原因；约 **96.79MiB** 仍保留。源码、当前构建产物及原前端备份保留。详情见 [集成记录](../web/LIQUID_GLASS.md#dashboard-glass-containers-and-cache-cleanup-2026-10-21)。

## 2026-10-21 全站玻璃容器与交付收尾

本次对应本地 HEAD `ea815d6` 加当前未提交工作区；未创建提交或发布。按用户要求结束功能扩展，更新 [前端说明](../web/README.md) 与 [当前集成及性能记录](../web/LIQUID_GLASS.md#shared-glass-surfaces-and-performance-2026-10-21)。

- 创建表单、列表/详情卡片、状态提示、Workflow 图及节点、日志面板、下拉选择与弹出菜单接入固定版本上游卡片材质。紧凑控件限制圆角半径，保留语义 DOM、透明效果和原有按钮/导航动画。下拉选择由轻量 Vue combobox/listbox 实现，取代此前原生 select；保留空值筛选、禁用项、键盘选择与取消。未增加 UI 框架、渐变或宣传文案。
- 静态材质按尺寸缓存复用，离屏延迟绘制，限制大容器栅格像素，空闲收缩 GPU 缓冲区；按钮仅复制变化帧，日志滚动按帧合并。400 万像素缓存约 16MB 仅指缓存 RGBA 位图，不代表应用总内存；未测量 FPS。透明输出不抓取任意底层 HTML，完整边界见集成记录。
- 最终 `npm test` **31/31**、生产构建通过；Dashboard 分块 537.08kB 的既有提示保留。Windows 完整 Go 流水线（编译、vet、controller-gen、再次编译、绝对 envtest 路径的默认全部测试）通过。生成物与 package.json/lockfile 对 HEAD 无内容差异；`git diff --check` 通过。
- 浏览器验证覆盖创建页选择与字段联动、筛选恢复、更多菜单、认证焦点、列表/详情/图节点及日志。图缩放 100%→110% 时节点材质位图保持 405×216；500 条测试日志完整显示并自动滚动到底部。320px 下菜单与触发器同宽且无页面横向溢出，空闲后再次打开材质正常，无捕获到的控制台错误/警告。
- 验证使用生产构建和隔离只读临时数据服务（18080，拒绝非 GET，不代理 Kubernetes），未执行集群写操作或新的真实集群验收。临时服务已关闭，开发预览保留在 5173；原前端备份、历史验证日期与缓存清理限制保持原记录。本次未改变后端接口或领域语义。

### 筛选复核与来源声明补充

- 补充 `web/README.md` 的直接上游仓库/演示链接、固定提交、AGPL-3.0 许可副本及 Vue 适配范围。
- 重新使用实际响应 `type` / `phase` 查询的只读数据复核：任务选择 Running 发出 `phase=Running` 并从 1 条变为 0 条；恢复全部后重新显示 1 条；选择 Cron 发出 `type=Cron` 并变为 0 条。工作流选择 Failed 发出 `phase=Failed` 并变为 0 条。选择控件、请求参数及结果更新在该环境下正常，未据此修改业务筛选逻辑。
- 本机 5173 开发服务的 `/api` 代理目标为 `localhost:8080`；复核时 8080 无监听，5173 任务页显示“未连接 Kubernetes 集群 / 无法连接到后端服务”。因此当时无法在真实后端数据上复验筛选，不能将其作为真实集群筛选通过的证据。
- 先前用于材质展示的临时 fixture 返回固定列表，不处理筛选参数；它只能证明选择交互，不能证明列表过滤。上述新检查补充了这一验证缺口，临时服务不进入交付内容。

## 2026-10-22 Go 版本升级

本次对应本地 HEAD `ea815d6` 加当前未提交工作区；保留已有前端修改及各日期的历史验收记录。

- Go 基线从 1.25.7 升至 **1.27.3**，即 [官方发布记录](https://go.dev/doc/devel/release#go1.27.3) 中 2026-10-19 发布的 1.27 系列最新补丁版。`go.mod`、Docker builder、DevContainer、开发文档及工作流示例/测试中的 Go 镜像同步版本；三个 CI workflow 已使用 `go-version-file: go.mod`，自动跟随升级。
- Windows amd64 本地工具链已下载；保留 `GOTOOLCHAIN=auto`，项目目录直接执行 `go version` 返回 `go1.27.3 windows/amd64`。`go mod tidy -diff` 通过，无需调整其他模块版本或 `go.sum`。
- Windows Go 完整流水线通过：`go build ./...`、`go vet ./...`、controller-gen v0.21.0（Windows module 路径）、生成后再次编译，以及设置绝对 `KUBEBUILDER_ASSETS` 后的 `go test ./... -count=1`。默认全部套件通过，包含 Controller / Handler envtest 和真实本地 TokenRequest/TokenReview 测试；CRD / RBAC / DeepCopy 与 Chart CRD 无内容差异，`git diff --check` 通过。
- Docker Hub 官方 `golang:1.27.3` 与 `golang:1.27.3-alpine` 标签存在。本机无 Docker CLI，本次未执行镜像构建、DevContainer 启动或真实集群验收；默认 Go 测试仍不含 `e2e` build tag 套件和 Token 自然过期慢测。
