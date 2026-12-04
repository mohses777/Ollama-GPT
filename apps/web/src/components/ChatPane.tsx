import { SquarePen, X } from 'lucide-react'
import { useActiveConversation, useConversations, useHealth, useMessages, useNotice, useSendMessage } from '../hooks'
import { useStreamStore } from '../stores'
import { Banner } from './Banner'
import { Icon, IconButton } from './Common'
import { Composer } from './Composer'
import { EmptyState, Messages } from './Messages'
import { PaneHeader, type PaneProps } from './PaneHeader'

export function ChatPane(pane: PaneProps) {
  const { activeId, newChat } = useActiveConversation()
  const conversations = useConversations()
  const messagesQuery = useMessages(activeId)
  const health = useHealth()
  const live = useStreamStore((s) => (activeId != null ? s.live[activeId] : undefined))
  const failures = useStreamStore((s) => s.failures)
  const { notice, tone, dismiss } = useNotice()
  const { send, stop } = useSendMessage()

  const messages = messagesQuery.data ?? []
  const title = conversations.data?.find((c) => c.id === activeId)?.title ?? 'New chat'
  const loading = activeId != null && messagesQuery.isPending

  return (
    <main className="flex min-w-0 flex-1 flex-col bg-panel">
      <PaneHeader title={title} {...pane}>
        <IconButton label="New chat" boxed onClick={newChat}>
          <Icon as={SquarePen} />
        </IconButton>
      </PaneHeader>

      {loading ? (
        <div className="min-h-0 flex-1" />
      ) : messages.length === 0 && !live ? (
        <EmptyState />
      ) : (
        <Messages conversationKey={activeId} messages={messages} live={live} failures={failures} />
      )}

      {health.data && !health.data.ready && (
        <Banner
          tone="danger"
          action={
            <button type="button" onClick={() => health.refetch()} className="underline underline-offset-2">
              Retry
            </button>
          }
        >
          {health.data.problem ?? 'The model is not ready.'}
        </Banner>
      )}
      {health.data?.data_in_onedrive && (
        <Banner tone="warn">Your data folder is inside OneDrive, so conversations may be uploaded.</Banner>
      )}
      {notice && (
        <Banner
          tone={tone}
          action={
            <button type="button" aria-label="Dismiss" onClick={dismiss}>
              <Icon as={X} />
            </button>
          }
        >
          {notice}
        </Banner>
      )}

      <Composer
        busy={live != null}
        focusKey={activeId}
        onSend={(text, ids) => send(text, ids)}
        onStop={() => activeId != null && stop(activeId)}
      />
    </main>
  )
}
