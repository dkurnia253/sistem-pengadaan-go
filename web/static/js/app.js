(() => {
  const storageKey = "sistem-pengadaan-ui";
  const desktopViewport = window.matchMedia("(min-width: 1024px)");
  const sidebar = document.getElementById("appSidebar");
  const backdrop = document.getElementById("sidebarBackdrop");
  const sidebarToggle = document.getElementById("sidebarToggle");
  const groups = Array.from(document.querySelectorAll("[data-nav-group]"));

  function readPreferences() {
    try {
      const saved = JSON.parse(localStorage.getItem(storageKey) || "{}");
      return saved && typeof saved === "object" ? saved : {};
    } catch {
      return {};
    }
  }

  function savePreferences(preferences) {
    try {
      localStorage.setItem(storageKey, JSON.stringify(preferences));
    } catch {
      // The UI remains usable when browser storage is unavailable.
    }
  }

  const preferences = readPreferences();

  function setGroupOpen(group, isOpen, persist = false) {
    const toggle = group.querySelector("[data-nav-toggle]");
    const panel = group.querySelector("[data-nav-panel]");
    if (!toggle || !panel) return;

    toggle.setAttribute("aria-expanded", String(isOpen));
    panel.classList.toggle("hidden", !isOpen);
    panel.toggleAttribute("hidden", !isOpen);
    group.classList.toggle("is-open", isOpen);

    if (persist) {
      preferences.groups = preferences.groups || {};
      preferences.groups[group.dataset.navGroup] = isOpen;
      savePreferences(preferences);
    }
  }

  groups.forEach((group) => {
    const key = group.dataset.navGroup;
    const hasActiveLink = Boolean(group.querySelector('[data-nav-item="true"]'));
    const savedState = preferences.groups && preferences.groups[key];
    setGroupOpen(group, hasActiveLink || savedState === true);

    group.querySelector("[data-nav-toggle]")?.addEventListener("click", (event) => {
      const current = event.currentTarget.getAttribute("aria-expanded") === "true";
      const nextState = !current;
      setGroupOpen(group, nextState, true);

      if (document.body.classList.contains("sidebar-collapsed") && nextState) {
        const panel = group.querySelector("[data-nav-panel]");
        const bounds = group.getBoundingClientRect();
        panel.style.top = `${Math.max(8, Math.min(bounds.top, window.innerHeight - 240))}px`;
      }
    });
  });

  function setMobileSidebarOpen(isOpen) {
    sidebar.classList.toggle("-translate-x-full", !isOpen);
    sidebar.classList.toggle("translate-x-0", isOpen);
    backdrop.classList.toggle("hidden", !isOpen);
    sidebarToggle.setAttribute("aria-expanded", String(isOpen));
    sidebarToggle.setAttribute("aria-label", isOpen ? "Tutup menu" : "Buka menu");
  }

  function setSidebarCollapsed(isCollapsed) {
    document.body.classList.toggle("sidebar-collapsed", isCollapsed);
    preferences.sidebarCollapsed = isCollapsed;
    savePreferences(preferences);
    sidebarToggle.setAttribute(
      "aria-label",
      desktopViewport.matches ? (isCollapsed ? "Perluas sidebar" : "Ciutkan sidebar") : "Buka menu",
    );
    sidebarToggle.setAttribute("aria-expanded", String(desktopViewport.matches && !isCollapsed));

    if (isCollapsed) {
      groups.forEach((group) => {
        const panel = group.querySelector("[data-nav-panel]");
        if (group.querySelector("[data-nav-toggle]")?.getAttribute("aria-expanded") !== "true") return;
        const bounds = group.getBoundingClientRect();
        panel.style.top = `${Math.max(8, Math.min(bounds.top, window.innerHeight - 240))}px`;
      });
    }
  }

  setSidebarCollapsed(Boolean(preferences.sidebarCollapsed));

  sidebarToggle.addEventListener("click", () => {
    if (desktopViewport.matches) {
      setSidebarCollapsed(!document.body.classList.contains("sidebar-collapsed"));
      return;
    }
    setMobileSidebarOpen(sidebar.classList.contains("-translate-x-full"));
  });

  document.querySelectorAll("[data-sidebar-close]").forEach((element) => {
    element.addEventListener("click", () => setMobileSidebarOpen(false));
  });

  sidebar.querySelectorAll(".nav-link").forEach((link) => {
    link.addEventListener("click", () => {
      if (!desktopViewport.matches) setMobileSidebarOpen(false);
    });
  });

  const userMenu = document.querySelector("[data-user-menu]");
  const userMenuToggle = userMenu?.querySelector("[data-user-menu-toggle]");
  const userMenuPanel = userMenu?.querySelector("[data-user-menu-panel]");

  function setUserMenuOpen(isOpen) {
    if (!userMenuToggle || !userMenuPanel) return;
    userMenuToggle.setAttribute("aria-expanded", String(isOpen));
    userMenuPanel.classList.toggle("hidden", !isOpen);
  }

  userMenuToggle?.addEventListener("click", () => {
    setUserMenuOpen(userMenuToggle.getAttribute("aria-expanded") !== "true");
  });

  document.addEventListener("click", (event) => {
    if (userMenu && !userMenu.contains(event.target)) setUserMenuOpen(false);
  });

  document.querySelectorAll("[data-modal-target]").forEach((trigger) => {
    trigger.addEventListener("click", () => {
      const modal = document.querySelector(trigger.dataset.modalTarget);
      if (!modal) return;
      modal.classList.remove("hidden");
      modal.classList.add("is-open");
      modal.setAttribute("aria-hidden", "false");
      document.body.classList.add("overflow-hidden");
      modal.querySelector("input, select, textarea, button")?.focus();
    });
  });

  function closeModal(modal) {
    modal.classList.add("hidden");
    modal.classList.remove("is-open");
    modal.setAttribute("aria-hidden", "true");
    if (!document.querySelector(".app-modal.is-open")) {
      document.body.classList.remove("overflow-hidden");
    }
  }

  document.querySelectorAll("[data-modal-close]").forEach((trigger) => {
    trigger.addEventListener("click", () => {
      const modal = trigger.closest(".app-modal");
      if (modal) closeModal(modal);
    });
  });

  document.querySelectorAll(".app-modal").forEach((modal) => {
    modal.setAttribute("aria-hidden", "true");
    modal.addEventListener("click", (event) => {
      if (event.target === modal) closeModal(modal);
    });
  });

  document.querySelectorAll("[data-alert-close]").forEach((button) => {
    button.addEventListener("click", () => button.closest('[role="alert"]')?.remove());
  });

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;
    setUserMenuOpen(false);
    if (!desktopViewport.matches) setMobileSidebarOpen(false);
    document.querySelectorAll(".app-modal.is-open").forEach(closeModal);
  });

  desktopViewport.addEventListener("change", (event) => {
    if (event.matches) setMobileSidebarOpen(false);
  });
})();
