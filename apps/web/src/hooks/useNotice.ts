import { useEffect } from 'react'
import { useNoticeStore } from '../stores'

export function useNotice() {
  const notice = useNoticeStore((s) => s.notice)
  const tone = useNoticeStore((s) => s.tone)
  const dismiss = useNoticeStore((s) => s.dismiss)

  useEffect(() => {
    if (!notice) return
    const timer = setTimeout(dismiss, 8000)
    return () => clearTimeout(timer)
  }, [notice, dismiss])

  return { notice, tone, dismiss }
}
