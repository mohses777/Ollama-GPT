import { useState } from 'react'
import { useDeleteAllConversations, useSystem } from '../../hooks'
import { formatBytes } from '../../lib/format'
import { ConfirmDialog } from '../ConfirmDialog'
import { CopyButton } from '../Markdown'
import { Field, Note, Section } from './Section'

export function DataSection() {
  const system = useSystem()
  const deleteAll = useDeleteAllConversations()
  const [confirming, setConfirming] = useState(false)
  const info = system.data

  return (
    <Section
      title="Data & privacy"
      description="Everything is stored in one folder on this computer. Nothing is sent anywhere except to Ollama, which also runs here."
    >
      {system.isPending && <p className="text-[12px] text-ink-muted">Loading...</p>}
      {system.isError && <Note tone="warn">{system.error.message}</Note>}

      {info && (
        <>
          <Field label="Data folder">
            <div className="flex flex-col items-end gap-2">
              <code className="break-all text-[11.5px]">{info.data_dir}</code>
              <CopyButton text={info.data_dir} label="copy path" />
            </div>
          </Field>
          <Field label="Stored">
            {info.conversations} conversations · {info.messages} messages · {formatBytes(info.data_bytes)}
          </Field>
          <Field label="Ollama address">{info.ollama_url}</Field>

          {info.data_in_onedrive && (
            <Note tone="warn">
              This folder is inside OneDrive, so your conversations may be uploaded to the cloud. Set
              WORKSPACE_DATA_DIR to a folder outside OneDrive.
            </Note>
          )}
          <Note>
            Conversations are not encrypted by the app. If this laptop could be lost or shared, turn on Windows disk
            encryption (BitLocker).
          </Note>

          <div className="border-t border-line pt-4">
            <button
              type="button"
              disabled={info.conversations === 0}
              onClick={() => setConfirming(true)}
              className="h-8 border border-danger/40 px-3 text-[12px] text-danger hover:bg-danger/10 disabled:border-line disabled:text-ink-faint disabled:hover:bg-transparent"
            >
              Delete all conversations
            </button>
            {confirming && (
              <ConfirmDialog
                title="Delete all conversations?"
                confirmLabel={deleteAll.isPending ? 'Deleting...' : 'Delete everything'}
                busy={deleteAll.isPending}
                onCancel={() => setConfirming(false)}
                onConfirm={() => deleteAll.mutate(undefined, { onSettled: () => setConfirming(false) })}
              >
                <p>
                  This permanently deletes {info.conversations} conversations and {info.messages} messages from this
                  computer. It cannot be undone.
                </p>
              </ConfirmDialog>
            )}
          </div>
        </>
      )}
    </Section>
  )
}
