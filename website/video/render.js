import { score } from './score.js'
import { spawnSync } from 'node:child_process'
import { copyFileSync, existsSync, mkdtempSync, unlinkSync, rmdirSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const directory = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(directory, '../..')
const preview = process.argv.includes('--preview')
const media = resolve(directory, '../public/media')
const output = join(media, 'gametosteam-overview.mp4')

function run(command, args, env = process.env) {
  const result = spawnSync(command, args, { cwd: root, env, stdio: 'inherit' })
  if (result.error) throw result.error
  if (result.status !== 0) throw new Error(`${command} failed (${result.status ?? result.signal})`)
}

const temp = mkdtempSync(join(tmpdir(), 'gametosteam-video-'))
const overlay = join(temp, 'overlay.json')
const base = join(temp, 'source.mp4')
const music = join(temp, 'music.f32')
const encoded = join(temp, 'overview.mp4')
try {
  writeFileSync(overlay, JSON.stringify({
    Replace: { [join(root, 'internal/ui/promo_render_test.go')]: join(directory, 'render.go') },
  }))
  run('go', ['test', '-mod=readonly', '-overlay', overlay, '-count=1', '-timeout', '15m', '-v', '-run', '^TestRenderGameToSteamOverview$', './internal/ui'], {
    ...process.env,
    GOPROXY: 'off',
    GOTOOLCHAIN: 'local',
    G2S_VIDEO_OUTPUT: base,
    G2S_VIDEO_ASSETS: directory,
    G2S_VIDEO_PREVIEW: preview ? '1' : '0',
  })
  if (!preview) {
    score(music)
    // Hold the last Steam frame behind the capture, including its native title bar.
    const edit = [
      '[0:v]split=3[body][steam][card]',
      '[body]trim=end_frame=510,setpts=PTS-STARTPTS,setsar=1[first]',
      '[card]trim=start_frame=510,setpts=PTS-STARTPTS,setsar=1,fade=out:st=2.6:d=0.4[last]',
      '[steam]trim=start_frame=509:end_frame=510,setpts=PTS-STARTPTS,setsar=1,tpad=stop_mode=clone:stop=179[desktop]',
      '[1:v]fps=30,scale=1400:-2:flags=lanczos,setsar=1,tpad=stop_mode=clone:stop_duration=1,trim=end_frame=180[window]',
      '[desktop][window]overlay=x=350:y=192[launch]',
      '[first][launch][last]concat=n=3:v=1:a=0[video]',
    ].join(';')
    run('ffmpeg', ['-hide_banner', '-loglevel', 'warning', '-i', base,
      '-i', join(directory, 'flotsam-launch.mp4'),
      '-f', 'f32le', '-ar', '48000', '-ac', '2', '-i', music,
      '-filter_complex', edit, '-map', '[video]', '-map', '2:a', '-r', '30',
      '-c:v', 'libx264', '-preset', 'medium', '-crf', '20', '-pix_fmt', 'yuv420p', '-c:a', 'aac', '-b:a', '192k', '-movflags', '+faststart', '-n', encoded])
    copyFileSync(encoded, output)
    console.log(output)
  }
} finally {
  for (const file of [overlay, base, music, encoded]) {
    if (existsSync(file)) unlinkSync(file)
  }
  rmdirSync(temp)
}
