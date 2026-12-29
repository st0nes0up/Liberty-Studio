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
    $("levels").textContent =
      ["Left", "Right", "Case (last known)"]
        .map((k) => {
          const n = d[k.split(" ")[0]];
          return k + " " + (n <= 5 ? n * 20 + "%" : "unknown");
        })
        .join("  ·  ") + "  ·  04.88";
    show(current);
    say(
      "A3947 connected. First install? After reboot, read again, select 1.0.0 defaults and apply.",
    );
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
$("refresh").click();
