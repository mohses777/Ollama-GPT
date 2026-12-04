import { PaneHeader, type PaneProps } from './PaneHeader'
import { AboutSection } from './settings/AboutSection'
import { AppearanceSection } from './settings/AppearanceSection'
import { DataSection } from './settings/DataSection'
import { ModelSection } from './settings/ModelSection'

export function SettingsPane(pane: PaneProps) {
  return (
    <main className="flex min-w-0 flex-1 flex-col bg-panel">
      <PaneHeader title="Settings" {...pane} />
      <div className="min-h-0 flex-1 overflow-y-auto px-8 pb-10">
        <div className="mx-auto flex w-full max-w-[760px] flex-col gap-5 pt-2">
          <AppearanceSection />
          <ModelSection />
          <DataSection />
          <AboutSection />
        </div>
      </div>
    </main>
  )
}
