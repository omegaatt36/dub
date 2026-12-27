const window = {};
const listeners = {};
const elements = { about: { showModal() { this.open = true; } } };
const document = {
  getElementById(id) { return elements[id] ??= {}; },
  addEventListener(name, listener) { listeners[name] = listener; },
  removeEventListener(name) { delete listeners[name]; },
};
const storage = new Map();
const localStorage = { getItem: key => storage.get(key), setItem: (key, value) => storage.set(key, value) };
const requests = [];
async function fetch(path) {
  requests.push(path);
  return { ok: true, json: async () => ({ tag: "v1.2.3", newer: true, notes: "<b>plain text</b>" }) };
}
async function testDesktop() {
  listeners["htmx:after:settle"]();
  if (requests.join() !== "/api/desktop-ready") throw new Error("unexpected default update check");
  elements["update-startup"].checked = true;
  elements["update-startup"].onchange();
  if (storage.get("dub-update-startup") !== "true") throw new Error("startup preference lost");
  await elements["update-check"].onclick();
  if (elements["update-notes"].textContent !== "<b>plain text</b>") throw new Error("notes are not plain text");
  elements["update-skip"].onclick();
  await elements["update-check"].onclick();
  if (storage.get("dub-skipped-version") !== "v1.2.3" || !elements["update-skip"].hidden) throw new Error("skip lost");
  await elements["update-open"].onclick();
  if (requests.at(-1) !== "/api/update/open?tag=v1.2.3") throw new Error("wrong release target");
}
