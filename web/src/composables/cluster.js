import { ref, watch } from 'vue'
import { localeTag, t } from '../i18n/index.js'

const CLUSTER_KEYWORDS = ['no kubernetes cluster', 'Bad Gateway', 'Failed to fetch', '请求超时']

export function useClusterStatus() {
  const clusterError = ref('')
  const clusterKind = ref('')

  watch(localeTag, () => {
    if (clusterKind.value) clusterError.value = t(clusterKind.value)
  })
  watch(clusterError, value => {
    if (!value) clusterKind.value = ''
  })

  function isClusterError(err) {
    const msg = err?.message || err?.toString()
    return CLUSTER_KEYWORDS.some(k => msg.includes(k))
  }

  function handleApiError(err, fallback) {
    if (isClusterError(err)) {
      if (err.message?.includes('no kubernetes cluster')) {
        clusterKind.value = 'cluster.noCluster'
      } else {
        clusterKind.value = 'cluster.backendUnavailable'
      }
      clusterError.value = t(clusterKind.value)
      return null
    }
    return typeof fallback === 'function' ? fallback(err) : err.message
  }

  return { clusterError, isClusterError, handleApiError }
}
