(() => {
  const element = (id) => document.getElementById(id);
  const dialog = element("about");
  const startup = element("update-startup");
  const check = element("update-check");
  const open = element("update-open");
  const skip = element("update-skip");
  const status = element("update-status");
  const notes = element("update-notes");
  startup.checked = localStorage.getItem("dub-update-startup") === "true";
  startup.onchange = () => localStorage.setItem("dub-update-startup", String(startup.checked));

  window.dubAbout = async () => {
    dialog.showModal();
    try {
      const response = await fetch("/api/update/about");
      if (!response.ok) throw new Error();
      const info = await response.json();
      element("build-info").textContent = `Version ${info.version} · ${info.commit} · ${info.buildDate}`;
    } catch {
      element("build-info").textContent = "Build information unavailable.";
    }
  };

  async function checkUpdates(automatic) {
    check.disabled = true;
    open.hidden = skip.hidden = true;
    notes.textContent = "";
    status.textContent = "Checking GitHub Releases…";
    try {
      const response = await fetch("/api/update/check", { method: "POST" });
      if (!response.ok) throw new Error();
      const release = await response.json();
      const skipped = localStorage.getItem("dub-skipped-version") === release.tag;
      status.textContent = release.newer
        ? `Dub ${release.tag} is available.${skipped ? " Skipped at startup." : ""}`
        : release.comparable ? "Dub is up to date." : `Latest stable release is ${release.tag}.`;
      notes.textContent = release.notes;
      open.hidden = false;
      skip.hidden = !release.newer || skipped;
      skip.onclick = () => {
        localStorage.setItem("dub-skipped-version", release.tag);
        skip.hidden = true;
        status.textContent = `Skipped ${release.tag} at startup.`;
      };
      open.onclick = async () => {
        try {
          const response = await fetch("/api/update/open?tag=" + encodeURIComponent(release.tag), { method: "POST" });
          if (!response.ok) throw new Error();
        } catch {
          status.textContent = "Could not open the release page.";
        }
      };
      if (automatic && release.newer && !skipped && !dialog.open) window.dubAbout();
    } catch {
      status.textContent = "Could not check GitHub Releases. Try again later.";
    } finally {
      check.disabled = false;
    }
  }

  check.onclick = () => checkUpdates(false);
  function desktopReady() {
    if (!element("main-content")) return;
    document.removeEventListener("htmx:after:settle", desktopReady);
    fetch("/api/desktop-ready", { method: "POST" }).catch(() => {
      window.__dubShowError?.("Could not receive folders from the desktop.");
    });
    if (startup.checked) checkUpdates(true);
  }
  document.addEventListener("htmx:after:settle", desktopReady);
})();
