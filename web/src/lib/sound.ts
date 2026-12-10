type SoundKind = "click" | "success" | "error" | "info" | "start" | "stop";

let enabled = localStorage.getItem("minehelm_sound") !== "off";
let ctx: AudioContext | null = null;

function audioContext(): AudioContext | null {
  if (typeof window === "undefined") return null;
  if (!ctx) {
    const Ctor = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!Ctor) return null;
    ctx = new Ctor();
  }
  if (ctx.state === "suspended") void ctx.resume();
  return ctx;
}

export function isSoundEnabled(): boolean {
  return enabled;
}

export function setSoundEnabled(value: boolean) {
  enabled = value;
  localStorage.setItem("minehelm_sound", value ? "on" : "off");
}

function tone(freq: number, start: number, duration: number, type: OscillatorType = "sine", volume = 0.025) {
  const c = audioContext();
  if (!c) return;
  const osc = c.createOscillator();
  const gain = c.createGain();
  osc.type = type;
  osc.frequency.setValueAtTime(freq, c.currentTime + start);
  gain.gain.setValueAtTime(0.0001, c.currentTime + start);
  gain.gain.exponentialRampToValueAtTime(volume, c.currentTime + start + 0.012);
  gain.gain.exponentialRampToValueAtTime(0.0001, c.currentTime + start + duration);
  osc.connect(gain);
  gain.connect(c.destination);
  osc.start(c.currentTime + start);
  osc.stop(c.currentTime + start + duration + 0.02);
}

export function playSound(kind: SoundKind = "click") {
  if (!enabled) return;
  switch (kind) {
    case "success":
      tone(620, 0, 0.09, "sine", 0.025);
      tone(880, 0.08, 0.12, "sine", 0.022);
      break;
    case "error":
      tone(240, 0, 0.1, "triangle", 0.03);
      tone(180, 0.09, 0.16, "triangle", 0.028);
      break;
    case "info":
      tone(520, 0, 0.08, "sine", 0.02);
      tone(700, 0.07, 0.12, "sine", 0.018);
      break;
    case "start":
      tone(320, 0, 0.08, "sine", 0.02);
      tone(440, 0.07, 0.09, "sine", 0.022);
      tone(660, 0.15, 0.13, "sine", 0.02);
      break;
    case "stop":
      tone(440, 0, 0.08, "sine", 0.02);
      tone(300, 0.07, 0.12, "sine", 0.02);
      break;
    default:
      tone(700, 0, 0.025, "triangle", 0.012);
  }
}
