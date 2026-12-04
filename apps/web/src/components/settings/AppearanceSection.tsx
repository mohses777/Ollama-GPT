import { Monitor, Moon, Sun, type LucideIcon } from 'lucide-react'
import { useThemeStore, type Theme } from '../../stores'
import { Icon } from '../Common'
import { Section } from './Section'

const options: { value: Theme; label: string; icon: LucideIcon }[] = [
  { value: 'dark', label: 'Dark', icon: Moon },
  { value: 'light', label: 'Light', icon: Sun },
  { value: 'system', label: 'System', icon: Monitor },
]

export function AppearanceSection() {
  const theme = useThemeStore((s) => s.theme)
  const setTheme = useThemeStore((s) => s.setTheme)

  return (
    <Section title="Appearance" description="Choose how Ollama GPT looks. System follows your Windows setting.">
      <div role="radiogroup" aria-label="Theme" className="grid grid-cols-3 gap-3">
        {options.map(({ value, label, icon }) => {
          const checked = theme === value
          return (
            <button
              key={value}
              type="button"
              role="radio"
              aria-checked={checked}
              onClick={() => setTheme(value)}
              className={`flex h-[68px] flex-col items-center justify-center gap-2 border text-[12px] ${
                checked
                  ? 'brackets border-line-strong bg-raised-2 text-ink'
                  : 'border-line text-ink-muted hover:border-line-strong hover:text-ink'
              }`}
            >
              <Icon as={icon} size={16} />
              {label}
            </button>
          )
        })}
      </div>
    </Section>
  )
}
