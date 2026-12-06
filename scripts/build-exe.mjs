import { execFileSync, spawn } from 'node:child_process'
import { cpSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const web = join(root, 'apps', 'web')
const server = join(root, 'apps', 'server')
const embedded = join(server, 'internal', 'webui', 'dist')
const release = join(root, 'release')
const version = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8')).version

function run(command, args, options = {}) {
  console.log(`> ${command} ${args.join(' ')}`)
  execFileSync(command, args, { stdio: 'inherit', ...options })
}

run('npm', ['run', 'build'], { cwd: web, shell: true })

for (const name of readdirSync(embedded)) {
  if (name !== 'README.txt') rmSync(join(embedded, name), { recursive: true, force: true })
}
cpSync(join(web, 'dist'), embedded, { recursive: true })

rmSync(release, { recursive: true, force: true })
mkdirSync(release, { recursive: true })
const exe = join(release, 'OllamaGPT.exe')
run(
  'go',
  [
    'build',
    '-trimpath',
    '-ldflags',
    `-H=windowsgui -s -w -X ollama-gpt/internal/version.Version=${version}`,
    '-o',
    exe,
    './cmd/app',
  ],
  { cwd: server, env: { ...process.env, CGO_ENABLED: '0', GOOS: 'windows', GOARCH: 'amd64' } },
)

const zip = join(release, `OllamaGPT-${version}-windows.zip`)
run(
  'powershell',
  ['-NoProfile', '-Command', `Compress-Archive -Path OllamaGPT.exe -DestinationPath '${zip.split(/[\/]/).pop()}' -Force`],
  { cwd: release },
)

const mb = (path) => (statSync(path).size / 1024 / 1024).toFixed(1)
console.log(`\nBuilt ${exe} (${mb(exe)} MB)`)
console.log(`Zip for sharing: ${zip} (${mb(zip)} MB)`)

if (process.argv.includes('--run')) {
  console.log('Starting the app...')
  spawn(exe, [], { detached: true, stdio: 'ignore' }).unref()
}
