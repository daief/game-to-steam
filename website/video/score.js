import { writeFileSync } from 'node:fs'

// 12 bars at 120 BPM. Render deterministic stereo PCM for the release build.
export function score(file) {
  const rate = 48000
  const out = new Float32Array(rate * 24 * 2)
  const { sin, exp, PI } = Math
  const tau = 2 * PI
  let seed = 173
  const noise = () => (seed = seed * 16807 % 2147483647) / 1073741824 - 1

  function mix(time, duration, gain, pan, voice) {
    const start = Math.round(time * rate)
    const count = Math.round(duration * rate)
    for (let i = 0; i < count && start + i < out.length / 2; i++) {
      const sample = gain * voice(i / rate) * Math.min(1, i / 50, (count - i) / 500)
      out[2 * (start + i)] += sample * Math.sqrt(1 - pan)
      out[2 * (start + i) + 1] += sample * Math.sqrt(1 + pan)
    }
  }

  function keys(time, midi, volume, pan, duration = 1.45) {
    const w = tau * 440 * 2 ** ((midi - 69) / 12)
    mix(time, duration, volume, pan, t => {
      const phase = w * t
      const tine = sin(phase + 1.3 * exp(-10 * t) * sin(2.01 * phase))
      return (tine + .35 * sin(phase * 1.003)) * exp(-3.4 * t / duration) * Math.min(1, t * 160)
    })
  }

  // Bass root followed by close electric piano voicings.
  const chords = [
    [38, 57, 61, 64, 66], [37, 56, 59, 61, 64],
    [35, 54, 57, 61, 62], [33, 52, 56, 59, 61],
  ]
  for (let bar = 0; bar < 12; bar++) {
    const start = bar * 2
    const [root, ...notes] = chords[bar === 11 ? 0 : bar % 4]
    const quiet = bar === 8 || bar === 11
    for (const beat of quiet ? [0] : [0, .78, 1.5]) {
      notes.forEach((n, i) => keys(start + beat + .012 * i, n,
        beat ? .034 : .061, (i - 1.5) * .32, quiet ? 2 : beat ? .46 : .93))
    }
    for (const beat of quiet ? [0] : [0, .75, 1, 1.76]) {
      const w = tau * 440 * 2 ** ((root + (beat > 1 ? 12 : 0) - 69) / 12)
      mix(start + beat, quiet ? 1.5 : beat % 1 ? .21 : .62, .18, 0,
        t => (sin(w * t) + .24 * sin(2 * w * t)) * exp(-3 * t) * Math.min(1, t * 90))
    }
    if (quiet || !bar) continue
    for (const beat of [0, 1, ...(bar % 2 ? [1.75] : [.75])]) {
      mix(start + beat, .36, .29, 0, t => sin(tau * (51 * t + 2.1 * (1 - exp(-37 * t)))) * exp(-13 * t))
    }
    for (const beat of [.5, 1.5]) {
      mix(start + beat, .24, .106, -.1, t => (noise() + .55 * sin(tau * 192 * t)) * exp(-21 * t))
    }
    for (let i = 0; i < 8; i++) {
      let previous = 0
      mix(start + i / 4 + i % 2 * .018, .12, i % 2 ? .044 : .018, .35, t => {
        const next = noise()
        const high = next - previous
        previous = next
        return high * exp(-48 * t)
      })
    }
  }

  // Leave space for the action, then reprise the opening motif at the menu.
  for (const [time, note] of [[.25, 69], [.75, 73], [1, 76], [1.75, 73], [2, 71],
    [6.25, 68], [6.75, 71], [7, 73], [10.5, 76], [11, 73], [11.75, 71],
    [12, 69], [14, 68], [14.75, 71], [15, 73], [18.75, 69], [19, 73],
    [19.5, 76], [20, 78], [20.75, 76], [21, 73], [21.75, 71], [22, 69]]) {
    keys(time, note, .085, -.12)
    keys(time + .375, note, .022, .58)
  }
  for (const frame of [114, 186, 254, 296, 350, 386, 474]) {
    mix(frame / 30, .11, .085, 0, t => (noise() * .4 + sin(tau * 920 * t)) * exp(-58 * t))
  }
  for (const end of [3, 13.8, 17, 21]) {
    let low = 0
    mix(end - .58, .82, .16, 0, t => {
      low += .16 * (noise() - low)
      return low * exp(-8 * Math.abs(t - .58))
    })
  }
  for (let i = 0; i < out.length; i++) {
    const fade = Math.min(1, (out.length - i) / (rate * 2.6))
    out[i] = .89 * Math.tanh(out[i] * 1.55) * fade
  }
  writeFileSync(file, new Uint8Array(out.buffer))
}
