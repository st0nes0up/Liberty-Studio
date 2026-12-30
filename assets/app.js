"use strict";
const $ = (id) => document.getElementById(id);
const token = location.hash.slice(1),
  base = "11661166113211331144114401f201f32d";
const bytes = (h) => h.match(/../g).map((x) => parseInt(x, 16));
const actions = [
  "Volume up",
  "Volume down",
  "Previous track",
  "Next track",
  "Cycle ANC",
  "Voice assistant",
  "Play / pause",
];
let current = "",
  busy = false,
  flashing = false,
  audio;
const maps = Array.from({ length: 8 }, (_, i) => {
  const title = ["Single tap", "Double tap", "Hold", "Triple tap"][i >> 1];
  if (!(i % 2))
    $("maps").append(
      Object.assign(document.createElement("span"), { textContent: title }),
    );
  const select = document.createElement("select"),
    choices = actions.slice();
  if (i === 2 || i === 3) choices[i] = "Microphone";
  if (i === 4) choices[4] = "Battery report";
  choices.forEach((v, k) => select.add(new Option(v, k)));
  select.setAttribute("aria-label", (i % 2 ? "Right " : "Left ") + title);
  $("maps").append(select);
  return select;
});
function show(h) {
  if (!/^[a-f0-9]{34}$/.test(h)) throw Error("Invalid profile");
  const p = bytes(h),
    b = bytes(base),
    v = p[5] >> 4;
  if (
    ![45, 27, 54, 63].includes(p[16]) ||
    v < 3 ||
    v > 6 ||
    ![3, 4].includes(p[7] >> 4) ||
    maps.some(
      (_, i) =>
        p[i * 2] !== b[i * 2] ||
        (p[i * 2 + 1] & 15) > 6 ||
        (![2, 3].includes(i) && p[i * 2 + 1] >> 4 !== b[i * 2 + 1] >> 4),
    )
  )
    throw Error(
      "Nonstandard controls. 1.0.0 defaults shown. Applying replaces your button table.",
    );
  maps.forEach((s, i) => (s.value = p[i * 2 + 1] & 15));
  $("mute").value = p[7] >> 4;
  $("voice").value = v > 4 ? v - 2 : v;
  $("speak").checked = v < 5;
  $("cycle").value = p[16];
}
function profile() {
  const p = bytes(base);
  p[5] = (+$("voice").value + ($("speak").checked ? 0 : 2)) << 4;
  p[7] = $("mute").value << 4;
  maps.forEach((s, i) => (p[i * 2 + 1] = (p[i * 2 + 1] & 240) | +s.value));
  p[16] = +$("cycle").value;
  return p.map((n) => n.toString(16).padStart(2, "0")).join("");
}
function say(m, error = false) {
  $("status").textContent = m;
  $("status").className = error ? "error" : "";
}
function lock() {
  $("controls").disabled = busy;
  $("refresh").disabled = $("pair").disabled = busy;
  $("read").disabled = busy || !$("pair").value;
  $("apply").disabled = !current || !$("installed").checked;
  $("flash").disabled = !current || !$("file").files.length;
}
function reset() {
  current = "";
  $("levels").replaceChildren();
  $("stamp").textContent = "";
  $("sound").disabled = true;
  $("applyEq").disabled = false;
  $("activeMode").textContent = "Read earbuds to see the current mode.";
  noiseButtons.forEach((b) => b.removeAttribute("aria-pressed"));
  curve(flat, "Read earbuds to load the current curve.");
  dirty = false;
  $("installed").checked = false;
  show(base);
  lock();
}
async function api(path, headers = {}, body) {
  const res = await fetch("/" + path, {
    method: "POST",
    headers: { "X-Session": token, "X-Pair": $("pair").value, ...headers },
    body,
  });
  if (!res.ok) throw Error("Session unavailable. Reopen Liberty Studio.");
  const result = await res.json();
  if (result.error) throw Error(result.error);
  return result;
}
async function run(fn) {
  if (busy) return;
  busy = true;
  lock();
  try {
    await fn();
  } catch (e) {
    say(e.message, true);
  } finally {
    busy = false;
    flashing = false;
    $("progress").hidden = true;
    lock();
  }
}
$("refresh").onclick = () =>
  run(async () => {
    reset();
    $("pair").replaceChildren();
    const list = await api("devices");
    list.forEach((a) => $("pair").add(new Option("Liberty 4 NC · " + a, a)));
    say(
      list.length
        ? "Read the selected pair to begin."
        : "Pair your Liberty 4 NC in Bluetooth settings, then refresh.",
    );
  });
$("pair").onchange = () => {
  reset();
  say("Read the selected pair.");
};
$("installed").onchange = $("file").onchange = lock;
$("read").onclick = () =>
  run(async () => {
    reset();
    say("Reading earbuds…");
    const d = await api("read");
    current = d.Profile;
    updateSound(d, true);
    show(current);
    say("Connected. Sound controls are ready.");
  });
$("apply").onclick = () =>
  run(async () => {
    say("Writing settings…");
    const d = await api("apply", {
      "X-Confirm": "1.0.0",
      "X-Before": current,
      "X-Next": profile(),
    });
    current = d.Profile;
    updateSound(d);
    say("Settings saved and verified.");
  });
$("defaults").onclick = () => {
  show(base);
  say("1.0.0 defaults selected. Apply to save them on your pair.");
};
$("save").onclick = () => {
  const link = document.createElement("a");
  link.download = "Liberty-1.0.0.json";
  link.href =
    "data:application/json," +
    encodeURIComponent(JSON.stringify({ profile: profile() }));
  link.click();
};
$("load").onclick = () => $("import").click();
$("import").onchange = () =>
  run(async () => {
    const f = $("import").files[0];
    $("import").value = "";
    if (!f || f.size > 1024) throw Error("Choose a 1.0.0 profile.");
    show(JSON.parse(await f.text()).profile);
    say("Profile loaded. Apply to save it.");
  });
$("preview").onclick = () => {
  audio?.pause();
  audio = new Audio(
    "/assets/" + ($("voice").value === "3" ? "original" : "bright") + ".wav",
  );
  audio.play();
};
$("flash").onclick = () => {
  $("target").textContent = $("pair").selectedOptions[0].text;
  $("confirm").showModal();
};
$("cancel").onclick = () => $("confirm").close();
$("install").onclick = () =>
  run(async () => {
    $("confirm").close();
    const f = $("file").files[0];
    if (!f || f.size !== 1319144)
      throw Error("Choose Liberty-Studio-1.0.0.ota from v1.0.0.");
    flashing = true;
    $("progress").value = 0;
    $("progress").hidden = false;
    say("Checking 1.0.0 package…");
    window.scrollTo(0, 0);
    reset();
    const r = await api("flash", { "X-Confirm": "INSTALL-1.0.0" }, f);
    say(r.Message);
  });
window.onbeforeunload = (e) => {
  if (flashing) {
    e.preventDefault();
    e.returnValue = "";
  }
};
setInterval(async () => {
  try {
    const p = await api("progress");
    if (flashing) {
      $("progress").value = p.Percent;
      say(p.Message);
    }
  } catch {
    if (!busy) say("Session closed. Reopen Liberty Studio.", true);
  }
}, 2000);

const flat = Array(8).fill(0);
const myEQ = [-40, -10, 0, 0, 20, 30, -60, 0];
const previousEQ = [-44, -7, 0, 0, 22, 27, -58, 0];
const noiseButtons = [...document.querySelectorAll("[data-mode]")];
let dirty = false,
  hearID = false;
const bands = ["100", "200", "400", "800", "1.6k", "3.2k", "6.4k", "12.8k"].map(
  (freq) => {
    const box = document.createElement("label");
    const input = Object.assign(document.createElement("input"), {
      type: "range",
      min: -60,
      max: 60,
      step: 1,
      value: 0,
    });
    input.setAttribute("aria-label", freq + " Hz");
    const value = document.createElement("output");
    const paint = () => {
      value.textContent = (+input.value > 0 ? "+" : "") + +input.value / 10;
      input.setAttribute("aria-valuetext", value.textContent + " dB");
    };
    input.oninput = () => {
      dirty = true;
      $("applyEq").disabled = hearID;
      paint();
      $("eqNote").textContent = "Unsaved curve. Choose Apply EQ to send it.";
    };
    box.append(value, input, freq);
    $("bands").append(box);
    return { input, paint };
  },
);
function curve(gains, note) {
  bands.forEach(({ input, paint }, i) => {
    input.value = gains[i];
    paint();
  });
  $("eqNote").textContent = note;
}
function updateSound(d, force = false) {
  $("sound").disabled = false;
  $("levels").replaceChildren();
  ["Left", "Right", "Case"].forEach((name, i) => {
    const cell = document.createElement("div");
    const percent = document.createElement("strong");
    const bar = document.createElement("progress");
    bar.max = 100;
    bar.setAttribute("aria-label", name + " battery");
    const valid = d[name] >= 0 && d[name] <= 5;
    bar.value = valid ? d[name] * 20 : 0;
    percent.textContent = valid ? bar.value + "%" : "—";
    cell.append(percent, name + (d.Charging[i] ? " ⚡" : ""), bar);
    $("levels").append(cell);
  });
  $("stamp").textContent =
    "Updated " +
    new Date().toLocaleTimeString() +
    " · 20% steps · Case shows last known charge";
  const detail = d.ANC === "manual" ? String(d.Manual) : d.ANC;
  noiseButtons.forEach((b) =>
    b.setAttribute(
      "aria-pressed",
      String(
        b.dataset.mode === d.Mode ||
          (d.Mode === "anc" && b.dataset.mode === detail),
      ),
    ),
  );
  const description = {
    manual: "Manual level " + d.Manual,
    adaptive:
      "Adaptive" +
      (d.Adaptive > 0 && d.Adaptive <= 5 ? " · " + d.Adaptive + "/5" : ""),
    transport: "Transportation",
  };
  $("activeMode").textContent =
    {
      anc: "ANC on · " + (description[d.ANC] || "Unknown"),
      off: "Noise cancellation off",
      transparency: "Transparency on",
    }[d.Mode] || "Unknown mode";
  hearID = d.HearID;
  $("applyEq").disabled = hearID;
  $("eqActions")
    .querySelectorAll("button:not(#readEq):not(#applyEq)")
    .forEach((b) => (b.disabled = hearID));
  bands.forEach((b) => (b.input.disabled = hearID));
  if (d.HearID)
    $("eqNote").textContent = "Turn off HearID in Soundcore to use custom EQ.";
  if (force || !dirty) {
    dirty = false;
    const outside = d.EQ.some((v) => Math.abs(v) > 60);
    curve(
      outside ? flat : d.EQ,
      d.HearID
        ? "Turn off HearID in Soundcore to use custom EQ."
        : outside
          ? "Outside ±6 dB. Showing a flat preview."
          : "Current earbud curve. Apply EQ saves changes.",
    );
    if (outside) $("applyEq").disabled = true;
  }
}
function preset(gains, name) {
  dirty = true;
  $("applyEq").disabled = hearID;
  curve(gains, name + " preview. Choose Apply EQ to send it.");
}
$("myEq").onclick = () => preset(myEQ, "My EQ");
$("previous").onclick = () => preset(previousEQ, "Previous tuning");
$("flat").onclick = () => preset(flat, "Flat");
$("readEq").onclick = () =>
  run(async () => {
    updateSound(await api("read"), true);
    say("Read current sound settings.");
  });
function writeSound(change) {
  run(async () => {
    say("Saving and checking earbuds…");
    const d = await api("sound", {}, JSON.stringify(change));
    updateSound(d, !!change.Gains);
    say(change.Gains ? "EQ saved and verified." : "Noise control verified.");
  });
}
noiseButtons.forEach(
  (b) => (b.onclick = () => writeSound({ Mode: b.dataset.mode })),
);
$("applyEq").onclick = () =>
  writeSound({ Gains: bands.map((b) => +b.input.value) });
setInterval(() => {
  if (!current || busy || document.hidden || $("confirm").open) return;
  run(async () => {
    try {
      updateSound(await api("read"));
    } catch (e) {
      $("stamp").textContent = "Disconnected · Showing last known values";
      $("sound").disabled = true;
      throw e;
    }
  });
}, 60000);
$("refresh").click();
