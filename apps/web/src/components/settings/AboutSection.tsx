import { useHealth, useSystem } from '../../hooks'
import { Field, Section } from './Section'

export function AboutSection() {
  const health = useHealth().data
  const system = useSystem().data

  return (
    <Section title="About" description="A private ChatGPT-style assistant that runs on your own computer.">
      <Field label="Name">Ollama GPT</Field>
      <Field label="Version">{system?.version ?? '—'}</Field>
      <Field label="Licence">MIT</Field>
      <Field label="Ollama">
        <span className="inline-flex items-center gap-2">
          <span
            aria-hidden="true"
            className={`size-1.5 rounded-full ${health?.ready ? 'bg-positive' : 'bg-danger'}`}
          />
          {health ? (health.ready ? 'Connected' : (health.problem ?? 'Not ready')) : 'Checking...'}
        </span>
      </Field>
    </Section>
  )
}
