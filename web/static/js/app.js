(() => {
  const storageKey = "sistem-pengadaan-ui";
  const desktopViewport = window.matchMedia("(min-width: 1024px)");
  const csrfToken = document.querySelector('meta[name="csrf-token"]')?.content || "";
  const nativeFetch = window.fetch.bind(window);
  window.fetch = (input, init = {}) => {
    const requestURL = new URL(input instanceof Request ? input.url : input, window.location.href);
    if (requestURL.origin !== window.location.origin) return nativeFetch(input, init);

    const headers = new Headers(input instanceof Request ? input.headers : undefined);
    new Headers(init.headers).forEach((value, name) => headers.set(name, value));
    headers.set("X-CSRF-Token", csrfToken);
    return nativeFetch(input, { ...init, headers });
  };
  const sidebar = document.getElementById("appSidebar");
  const backdrop = document.getElementById("sidebarBackdrop");
  const sidebarToggle = document.getElementById("sidebarToggle");
  const groups = Array.from(document.querySelectorAll("[data-nav-group]"));
  const modalFocusReturn = new WeakMap();
  let modalIndex = 0;

  const delegatedActions = {
    "toggle-so": () => window.toggleSO(),
    "load-so-items": () => window.loadSOItems(),
    "apply-price": (element) => window.applyPrice(element),
    "calc-row": (element) => window.calcRow(element),
    "remove-po-row": (element) => window.removePORow(element),
    "add-po-row": () => window.addPORow(),
    "sales-product-change": (element) => {
      window.applySellPrice(element);
      window.checkDuplicateSOProducts();
    },
    "calc-so-row": (element) => window.calcSORow(element),
    "remove-so-row": (element) => window.removeSORow(element),
    "add-so-row": () => window.addSORow(),
    "calc-sell": () => window.calcSell(),
    "calc-invoice-preview": () => window.calcInvoicePreview(),
    "submit-form": (element) => element.form?.requestSubmit(),
  };

  function runDelegatedAction(event, attribute) {
    if (!(event.target instanceof Element)) return;
    const element = event.target.closest(`[${attribute}]`);
    if (!element) return;
    const action = delegatedActions[element.getAttribute(attribute)];
    action?.(element);
  }

  document.addEventListener("change", (event) => runDelegatedAction(event, "data-onchange"));
  document.addEventListener("input", (event) => runDelegatedAction(event, "data-oninput"));
  document.addEventListener("click", (event) => runDelegatedAction(event, "data-onclick"));

  function positionComboListbox(input, listbox) {
    const bounds = input.getBoundingClientRect();
    const width = Math.min(bounds.width, window.innerWidth - 16);
    const maxHeight = Math.min(288, window.innerHeight - 16);
    const listHeight = Math.min(Math.max(listbox.scrollHeight, 48), maxHeight);
    const spaceBelow = window.innerHeight - bounds.bottom;
    const openAbove = spaceBelow < listHeight + 8 && bounds.top > spaceBelow;
    listbox.style.left = `${Math.max(8, Math.min(bounds.left, window.innerWidth - width - 8))}px`;
    listbox.style.width = `${width}px`;
    listbox.style.maxHeight = `${maxHeight}px`;
    listbox.style.top = `${openAbove ? Math.max(8, bounds.top - listHeight - 4) : Math.min(window.innerHeight - listHeight - 8, bounds.bottom + 4)}px`;
  }

  const comparisonChart = document.getElementById("dashboardComparisonChart");
  if (comparisonChart) {
    const values = [
      { label: "PO Approved", value: Number(comparisonChart.dataset.po), raw: comparisonChart.dataset.po, color: "#475569" },
      { label: "Invoice bruto", value: Number(comparisonChart.dataset.gross), raw: comparisonChart.dataset.gross, color: "#1d4ed8" },
      { label: "Net invoice", value: Number(comparisonChart.dataset.net), raw: comparisonChart.dataset.net, color: "#047857" },
    ];
    const bars = comparisonChart.querySelector("[data-comparison-bars]");
    const chartDescription = comparisonChart.querySelector("#profitChartDescription");
    const maximum = Math.max(1, ...values.map((entry) => Math.max(0, entry.value)));
    const svgNS = "http://www.w3.org/2000/svg";

    values.forEach((entry, index) => {
      const x = 58 + index * 138;
      const height = Math.max(2, Math.max(0, entry.value) / maximum * 122);
      const rect = document.createElementNS(svgNS, "rect");
      rect.setAttribute("x", String(x));
      rect.setAttribute("y", String(174 - height));
      rect.setAttribute("width", "72");
      rect.setAttribute("height", String(height));
      rect.setAttribute("rx", "5");
      rect.setAttribute("fill", entry.color);
      bars.appendChild(rect);

      const label = document.createElementNS(svgNS, "text");
      label.setAttribute("x", String(x + 36));
      label.setAttribute("y", "198");
      label.setAttribute("text-anchor", "middle");
      label.setAttribute("fill", "#334155");
      label.setAttribute("font-size", "12");
      label.textContent = entry.label;
      bars.appendChild(label);
    });

    chartDescription.textContent = values.map((entry) => `${entry.label}: ${window.formatIDR(entry.raw)}`).join(". ");
    const chartDetails = document.createElement("dl");
    chartDetails.className = "mt-3 grid grid-cols-1 gap-2 text-sm sm:grid-cols-3";
    values.forEach((entry) => {
      const row = document.createElement("div");
      row.className = "flex items-center justify-between gap-3";
      const label = document.createElement("dt");
      label.className = "text-slate-600";
      label.textContent = entry.label;
      const value = document.createElement("dd");
      value.className = "font-semibold tabular-nums text-slate-900";
      value.textContent = window.formatIDR(entry.raw);
      row.append(label, value);
      chartDetails.appendChild(row);
    });
    comparisonChart.appendChild(chartDetails);
  }

  const monthlySalesChart = document.getElementById("dashboardMonthlySalesChart");
  if (monthlySalesChart) {
    const monthlySales = Array.from(document.querySelectorAll("[data-monthly-sales-row]"))
      .map((row) => ({
        month: row.dataset.month,
        salesOrder: Number(row.dataset.salesOrder) || 0,
        salesOrderRaw: row.dataset.salesOrder,
        invoice: Number(row.dataset.invoice) || 0,
        invoiceRaw: row.dataset.invoice,
      }))
      .reverse();
    const bars = monthlySalesChart.querySelector("[data-monthly-sales-bars]");
    if (monthlySales.length && bars) {
      const width = Math.max(480, monthlySales.length * 76 + 24);
      const step = (width - 72) / monthlySales.length;
      const baseline = 188;
      const top = 36;
      const maximum = Math.max(1, ...monthlySales.flatMap((month) => [month.salesOrder, month.invoice]));
      const svgNS = "http://www.w3.org/2000/svg";
      monthlySalesChart.setAttribute("viewBox", `0 0 ${width} 240`);
      monthlySalesChart.setAttribute("width", String(width));
      bars.appendChild(document.createElementNS(svgNS, "line"));
      const axis = bars.lastChild;
      axis.setAttribute("x1", "28");
      axis.setAttribute("x2", String(width - 16));
      axis.setAttribute("y1", String(baseline));
      axis.setAttribute("y2", String(baseline));
      axis.setAttribute("stroke", "#cbd5e1");
      axis.setAttribute("stroke-width", "1");

      monthlySales.forEach((month, index) => {
        const group = document.createElementNS(svgNS, "g");
        const center = 36 + step * (index + 0.5);
        const items = [
          { label: "Sales Order", value: month.salesOrder, raw: month.salesOrderRaw, offset: -10, color: "#1d4ed8" },
          { label: "Invoice Terbit", value: month.invoice, raw: month.invoiceRaw, offset: 10, color: "#047857" },
        ];
        items.forEach((item) => {
          const height = item.value > 0 ? Math.max(2, item.value / maximum * (baseline - top)) : 0;
          const rect = document.createElementNS(svgNS, "rect");
          rect.setAttribute("x", String(center + item.offset - 8));
          rect.setAttribute("y", String(baseline - height));
          rect.setAttribute("width", "16");
          rect.setAttribute("height", String(height));
          rect.setAttribute("rx", "3");
          rect.setAttribute("fill", item.color);
          const title = document.createElementNS(svgNS, "title");
          title.textContent = `${month.month} — ${item.label}: ${window.formatIDR(item.raw)}`;
          rect.appendChild(title);
          group.appendChild(rect);
        });
        const label = document.createElementNS(svgNS, "text");
        label.setAttribute("x", String(center));
        label.setAttribute("y", "212");
        label.setAttribute("text-anchor", "middle");
        label.setAttribute("fill", "#334155");
        label.setAttribute("font-size", "11");
        label.textContent = month.month;
        group.appendChild(label);
        bars.appendChild(group);
      });
    }
  }

  const productSalesChart = document.getElementById("dashboardProductSalesChart");
  if (productSalesChart) {
    const products = Array.from(document.querySelectorAll("[data-product-sales-row]"))
      .map((row) => ({
        name: row.dataset.productName,
        value: Number(row.dataset.productRevenue) || 0,
        cents: window.parseMoneyCents(row.dataset.productRevenue) || 0n,
      }));
    const totalCents = window.parseMoneyCents(productSalesChart.dataset.total) || 0n;
    const total = Math.max(0, Number(productSalesChart.dataset.total) || 0);
    const rankedCents = products.reduce((sum, product) => sum + product.cents, 0n);
    const otherCents = totalCents > rankedCents ? totalCents - rankedCents : 0n;
    if (otherCents > 0n) products.push({ name: "Lainnya", value: Number(otherCents) / 100, cents: otherCents });

    const slices = productSalesChart.querySelector("[data-product-sales-slices]");
    const circumference = 2 * Math.PI * 72;
    const colors = ["#1d4ed8", "#047857", "#b45309", "#7c3aed", "#be123c", "#0e7490", "#4d7c0f", "#a21caf", "#c2410c", "#475569", "#94a3b8"];
    let offset = 0;
    if (slices && total > 0) {
      products.forEach((product, index) => {
        if (product.value <= 0) return;
        const length = product.value / total * circumference;
        const circle = document.createElementNS("http://www.w3.org/2000/svg", "circle");
        circle.setAttribute("cx", "110");
        circle.setAttribute("cy", "110");
        circle.setAttribute("r", "72");
        circle.setAttribute("fill", "none");
        circle.setAttribute("stroke", colors[index % colors.length]);
        circle.setAttribute("stroke-width", "28");
        circle.setAttribute("stroke-dasharray", `${length} ${circumference - length}`);
        circle.setAttribute("stroke-dashoffset", String(-offset));
        circle.setAttribute("aria-hidden", "true");
        const title = document.createElementNS("http://www.w3.org/2000/svg", "title");
        title.textContent = `${product.name}: ${window.formatIDRCents(product.cents)}`;
        circle.appendChild(title);
        slices.appendChild(circle);
        offset += length;
      });
    }
  }

  const companyLogoInput = document.getElementById("companyLogoInput");
  let companyLogoPreviewURL = "";
  companyLogoInput?.addEventListener("change", () => {
    const file = companyLogoInput.files?.[0];
    if (!file) return;
    const preview = document.getElementById("companyLogoPreview");
    if (companyLogoPreviewURL) URL.revokeObjectURL(companyLogoPreviewURL);
    companyLogoPreviewURL = URL.createObjectURL(file);
    const image = document.createElement("img");
    image.className = "h-full w-full object-contain";
    image.alt = "Pratinjau logo perusahaan";
    image.src = companyLogoPreviewURL;
    preview.replaceChildren(image);
  });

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

  function positionGroupPanel(group) {
    const panel = group.querySelector("[data-nav-panel]");
    if (!panel) return;
    const bounds = group.getBoundingClientRect();
    panel.style.top = `${Math.max(8, Math.min(bounds.top, window.innerHeight - 240))}px`;
  }

  function setGroupOpen(group, isOpen, persist = false) {
    const toggle = group.querySelector("[data-nav-toggle]");
    const panel = group.querySelector("[data-nav-panel]");
    if (!toggle || !panel) return;

    toggle.setAttribute("aria-expanded", String(isOpen));
    panel.classList.toggle("is-expanded", isOpen);
    panel.inert = !isOpen;
    panel.setAttribute("aria-hidden", String(!isOpen));
    group.classList.toggle("is-open", isOpen);

    if (persist) {
      preferences.groups = preferences.groups || {};
      preferences.groups[group.dataset.navGroup] = isOpen;
      group.dataset.navPinned = String(isOpen);
      savePreferences(preferences);
    }
  }

  groups.forEach((group) => {
    const key = group.dataset.navGroup;
    const hasActiveLink = Boolean(group.querySelector('[data-nav-item="true"]'));
    const savedState = preferences.groups && preferences.groups[key];
    group.dataset.navPinned = String(savedState === true);
    setGroupOpen(group, hasActiveLink || savedState === true);

    group.querySelector("[data-nav-toggle]")?.addEventListener("click", (event) => {
      const current = event.currentTarget.getAttribute("aria-expanded") === "true";
      const nextState = !current;
      setGroupOpen(group, nextState, true);

      if (document.body.classList.contains("sidebar-collapsed") && nextState) positionGroupPanel(group);
    });

    group.addEventListener("pointerenter", (event) => {
      if (!desktopViewport.matches || event.pointerType === "touch" || group.dataset.navPinned === "true") return;
      setGroupOpen(group, true);
      if (document.body.classList.contains("sidebar-collapsed")) positionGroupPanel(group);
    });

    group.addEventListener("pointerleave", () => {
      if (!desktopViewport.matches || group.dataset.navPinned === "true" || group.contains(document.activeElement)) return;
      setGroupOpen(group, false);
    });

    group.addEventListener("focusin", () => {
      if (desktopViewport.matches && group.dataset.navPinned !== "true") setGroupOpen(group, true);
    });

    group.addEventListener("focusout", (event) => {
      if (desktopViewport.matches && group.dataset.navPinned !== "true" && !group.contains(event.relatedTarget)) {
        setGroupOpen(group, false);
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
        if (group.querySelector("[data-nav-toggle]")?.getAttribute("aria-expanded") !== "true") return;
        positionGroupPanel(group);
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

  let searchableSelectIndex = 0;
  function initializeSearchableSelects(root = document) {
    root.querySelectorAll("select[data-searchable]").forEach((select) => {
      if (select.dataset.searchableReady) return;
      select.dataset.searchableReady = "true";
      searchableSelectIndex += 1;
      const required = select.required;

      const wrapper = document.createElement("div");
      wrapper.className = "searchable-combobox relative w-full";
      const input = document.createElement("input");
      input.type = "search";
      input.className = `${select.className} searchable-combobox-input`;
      input.placeholder = select.dataset.searchablePlaceholder || "Ketik untuk mencari";
      input.setAttribute("aria-label", select.dataset.searchableLabel || "Cari pilihan");
      input.setAttribute("role", "combobox");
      input.setAttribute("aria-autocomplete", "list");
      input.setAttribute("aria-expanded", "false");
      input.setAttribute("aria-haspopup", "listbox");
      input.autocomplete = "off";
      input.spellcheck = false;
      input.required = required;
      input.id = `searchableCombobox${searchableSelectIndex}`;
      if (select.hasAttribute("aria-invalid")) input.setAttribute("aria-invalid", select.getAttribute("aria-invalid"));
      const originalSelectID = select.id;

      const listbox = document.createElement("div");
      listbox.className = "searchable-combobox-list hidden";
      listbox.id = `searchableOptions${searchableSelectIndex}`;
      listbox.setAttribute("role", "listbox");
      listbox.setAttribute("aria-label", input.getAttribute("aria-label"));
      listbox.dataset.positionFor = input.id;
      input.setAttribute("aria-controls", listbox.id);

      if (!select.id) select.id = `searchableSelect${searchableSelectIndex}`;
      select.parentElement.insertBefore(wrapper, select);
      wrapper.append(input, listbox, select);
      if (originalSelectID) {
        document.querySelectorAll("label[for]").forEach((label) => {
          if (label.htmlFor === originalSelectID) label.htmlFor = input.id;
        });
      }
      select.classList.add("sr-only");
      select.tabIndex = -1;
      select.setAttribute("aria-hidden", "true");
      select.required = false;
      input.value = select.selectedOptions[0]?.value ? select.selectedOptions[0].textContent.trim() : "";
      document.body.appendChild(listbox);

      let items = [];
      let activeIndex = -1;
      let debounceTimer = null;
      let requestController = null;
      let requestNumber = 0;
      const minLength = Number(select.dataset.searchableMinLength || 4);
      input.minLength = minLength;

      function positionListbox() {
        positionComboListbox(input, listbox);
      }

      function closeList() {
        listbox.classList.add("hidden");
        input.setAttribute("aria-expanded", "false");
        input.removeAttribute("aria-activedescendant");
        activeIndex = -1;
      }

      function setStatus(message) {
        listbox.replaceChildren();
        const status = document.createElement("div");
        status.className = "px-3 py-2 text-sm text-slate-600";
        status.setAttribute("role", "status");
        status.textContent = message;
        listbox.appendChild(status);
        listbox.classList.remove("hidden");
        positionListbox();
        input.setAttribute("aria-expanded", "true");
      }

      function findOption(item) {
        return Array.from(select.options).find((option) => option.value === String(item.id));
      }

      function chooseItem(item) {
        let option = findOption(item);
        if (!option) {
          option = new Option(item.label, String(item.id));
          select.add(option);
        } else {
          option.textContent = item.label;
        }
        if (item.sell_price !== undefined) option.dataset.price = item.sell_price_exact || item.sell_price;
        if (item.buy_price !== undefined) option.dataset.buy = item.buy_price_exact || item.buy_price;
        select.value = String(item.id);
        input.value = option.textContent.trim();
        input.setCustomValidity("");
        closeList();
        select.dispatchEvent(new Event("change", { bubbles: true }));
      }

      function localOptions() {
        return Array.from(select.options)
          .filter((option) => option.value)
          .slice(0, 20)
          .map((option) => ({ id: option.value, label: option.textContent.trim() }));
      }

      function renderItems(nextItems) {
        items = nextItems;
        activeIndex = -1;
        listbox.replaceChildren();
        if (items.length === 0) {
          setStatus("Tidak ada hasil yang cocok.");
          return;
        }
        items.forEach((item, index) => {
          const button = document.createElement("button");
          button.type = "button";
          button.id = `${listbox.id}-option-${index}`;
          button.className = "searchable-combobox-option";
          button.setAttribute("role", "option");
          button.setAttribute("aria-selected", "false");
          button.textContent = item.label;
          button.addEventListener("mousedown", (event) => event.preventDefault());
          button.addEventListener("click", () => chooseItem(item));
          listbox.appendChild(button);
        });
        listbox.classList.remove("hidden");
        positionListbox();
        input.setAttribute("aria-expanded", "true");
      }

      function setActiveOption(nextIndex) {
        const options = Array.from(listbox.querySelectorAll('[role="option"]'));
        if (!options.length) return;
        activeIndex = (nextIndex + options.length) % options.length;
        options.forEach((option, index) => option.setAttribute("aria-selected", String(index === activeIndex)));
        input.setAttribute("aria-activedescendant", options[activeIndex].id);
        options[activeIndex].scrollIntoView({ block: "nearest" });
      }

      async function search() {
        const query = input.value.trim();
        if (Array.from(query).length < minLength) {
          setStatus(query ? `Ketik minimal ${minLength} karakter untuk mencari.` : "Mulai ketik untuk mencari pilihan.");
          return;
        }
        if (!select.dataset.searchableUrl) {
          const normalized = query.toLocaleLowerCase("id-ID");
          renderItems(localOptions().filter((item) => item.label.toLocaleLowerCase("id-ID").includes(normalized)));
          return;
        }
        if (requestController) requestController.abort();
        requestController = new AbortController();
        const currentRequest = ++requestNumber;
        setStatus("Memuat hasil pencarian…");
        const url = new URL(select.dataset.searchableUrl, window.location.origin);
        url.searchParams.set("q", query);
        if (select.dataset.searchableUrl.includes("/purchasing/products")) {
          const vendor = document.getElementById("vendorSelect");
          if (vendor?.value) url.searchParams.set("vendor_id", vendor.value);
        }
        try {
          const response = await fetch(url, {
            headers: { Accept: "application/json", "X-CSRF-Token": csrfToken },
            credentials: "same-origin",
            signal: requestController.signal,
          });
          if (!response.ok) throw new Error("Pencarian gagal. Coba lagi.");
          const results = await response.json();
          if (!Array.isArray(results)) throw new Error("Format hasil pencarian tidak valid.");
          if (currentRequest === requestNumber) renderItems(results);
        } catch (error) {
          if (error.name === "AbortError" || currentRequest !== requestNumber) return;
          setStatus(error.message || "Pencarian gagal. Coba lagi.");
        }
      }

      function scheduleSearch(immediate = false) {
        window.clearTimeout(debounceTimer);
        if (immediate) {
          search();
          return;
        }
        debounceTimer = window.setTimeout(search, 275);
      }

      input.addEventListener("focus", () => renderItems(localOptions()));
      input.addEventListener("input", () => {
        requestNumber += 1;
        if (requestController) requestController.abort();
        if (select.value) {
          select.value = "";
          input.setCustomValidity(input.required ? "Pilih salah satu hasil pencarian." : "");
          if (!select.getAttribute("onchange")?.includes(".submit()")) {
            select.dispatchEvent(new Event("change", { bubbles: true }));
          }
        }
        const queryLength = Array.from(input.value.trim()).length;
        setStatus(queryLength >= minLength ? "Mencari pilihan…" : `Ketik minimal ${minLength} karakter untuk mencari.`);
        scheduleSearch();
      });

      input.addEventListener("keydown", (event) => {
        if (event.key === "ArrowDown") {
          event.preventDefault();
          if (listbox.classList.contains("hidden")) scheduleSearch(true);
          else setActiveOption(activeIndex + 1);
        } else if (event.key === "ArrowUp") {
          event.preventDefault();
          setActiveOption(activeIndex < 0 ? 0 : activeIndex - 1);
        } else if (event.key === "Enter") {
          if (items.length && listbox.querySelector('[role="option"]')) {
            event.preventDefault();
            chooseItem(items[activeIndex >= 0 ? activeIndex : 0]);
          } else if (Array.from(input.value.trim()).length >= minLength && !listbox.querySelector('[role="option"]')) {
            event.preventDefault();
            scheduleSearch(true);
          }
        } else if (event.key === "Escape") {
          closeList();
        }
      });

      select.addEventListener("change", () => {
        const selected = select.selectedOptions[0];
        if (selected?.value) {
          input.value = selected.textContent.trim();
          input.setCustomValidity("");
        } else if (input.required) {
          input.setCustomValidity("Pilih salah satu hasil pencarian.");
        }
      });

      const form = select.form;
      form?.addEventListener("submit", (event) => {
        input.setCustomValidity(input.required && !select.value ? "Pilih salah satu hasil pencarian." : "");
        if (input.required && !select.value) {
          event.preventDefault();
          input.reportValidity();
          input.focus();
        }
      });

      input.disabled = select.disabled;
      new MutationObserver(() => {
        input.disabled = select.disabled;
      }).observe(select, { attributes: true, attributeFilter: ["disabled"] });
    });
  }
  window.initializeSearchableSelects = initializeSearchableSelects;
  initializeSearchableSelects();

  document.addEventListener("click", (event) => {
    document.querySelectorAll(".searchable-combobox").forEach((wrapper) => {
      const listbox = document.getElementById(wrapper.querySelector('[role="combobox"]')?.getAttribute("aria-controls"));
      if (wrapper.contains(event.target) || listbox?.contains(event.target)) return;
      listbox?.classList.add("hidden");
      wrapper.querySelector(".searchable-combobox-input")?.setAttribute("aria-expanded", "false");
    });
  });

  function repositionOpenComboboxes() {
    document.querySelectorAll(".searchable-combobox-list:not(.hidden)").forEach((listbox) => {
      const input = document.getElementById(listbox.dataset.positionFor);
      if (!input || !input.isConnected) {
        listbox.remove();
        return;
      }
      positionComboListbox(input, listbox);
    });
  }
  window.addEventListener("scroll", repositionOpenComboboxes, true);
  window.addEventListener("resize", repositionOpenComboboxes);

  document.querySelectorAll("[data-modal-target]").forEach((trigger) => {
    trigger.addEventListener("click", () => {
      const modal = document.querySelector(trigger.dataset.modalTarget);
      if (!modal) return;
      modalFocusReturn.set(modal, trigger);
      modal.setAttribute("role", "dialog");
      modal.setAttribute("aria-modal", "true");
      const heading = modal.querySelector(".modal-title");
      if (heading) {
        if (!heading.id) {
          modalIndex += 1;
          heading.id = `modalTitle${modalIndex}`;
        }
        modal.setAttribute("aria-labelledby", heading.id);
      }
      modal.classList.remove("hidden");
      modal.classList.add("is-open");
      modal.setAttribute("aria-hidden", "false");
      document.body.classList.add("overflow-hidden");
      modal.querySelector("input, select, textarea, button")?.focus();
    });
  });

  function closeModal(modal) {
    const activeElement = document.activeElement;
    modal.classList.add("hidden");
    modal.classList.remove("is-open");
    modal.setAttribute("aria-hidden", "true");
    if (activeElement && modal.contains(activeElement)) {
      modalFocusReturn.get(modal)?.focus();
    }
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

  const reasonDialog = document.getElementById("reasonDialog");
  const reasonForm = document.getElementById("reasonForm");
  const reasonInput = document.getElementById("reasonInput");
  let reasonTrigger = null;
  document.querySelectorAll("[data-reason-modal]").forEach((trigger) => {
    trigger.addEventListener("click", () => {
      if (!reasonDialog || !reasonForm || !reasonInput) return;
      reasonTrigger = trigger;
      reasonForm.action = trigger.dataset.reasonAction;
      reasonInput.name = trigger.dataset.reasonField || "cancel_reason";
      reasonInput.value = "";
      document.getElementById("reasonDialogTitle").textContent = trigger.dataset.reasonTitle || "Alasan diperlukan";
      document.getElementById("reasonDialogDescription").textContent =
        trigger.dataset.reasonDescription || "Tuliskan alasan sebelum melanjutkan.";
      reasonForm.querySelector('[type="submit"]').textContent = trigger.dataset.reasonSubmit || "Lanjutkan";
      reasonDialog.showModal();
      reasonInput.focus();
    });
  });

  document.querySelectorAll("[data-reason-close]").forEach((button) => {
    button.addEventListener("click", () => reasonDialog?.close());
  });

  reasonDialog?.addEventListener("close", () => {
    reasonTrigger?.focus();
    reasonTrigger = null;
  });

  const confirmDialog = document.getElementById("confirmDialog");
  let pendingConfirmation = null;
  document.querySelectorAll("form[data-confirm-message]").forEach((form) => {
    form.addEventListener("submit", (event) => {
      if (form.dataset.confirmed === "true") {
        delete form.dataset.confirmed;
        return;
      }
      event.preventDefault();
      pendingConfirmation = { form, submitter: event.submitter };
      document.getElementById("confirmDialogDescription").textContent = form.dataset.confirmMessage;
      confirmDialog?.showModal();
    });
  });

  confirmDialog?.querySelector("[data-confirm-close]")?.addEventListener("click", () => {
    pendingConfirmation?.form.querySelector('[type="submit"]')?.focus();
    confirmDialog.close();
    pendingConfirmation = null;
  });

  confirmDialog?.querySelector("[data-confirm-submit]")?.addEventListener("click", () => {
    const pending = pendingConfirmation;
    if (!pending) return;
    pending.form.dataset.confirmed = "true";
    confirmDialog.close();
    pendingConfirmation = null;
    if (pending.submitter) pending.form.requestSubmit(pending.submitter);
    else pending.form.requestSubmit();
  });

  confirmDialog?.addEventListener("close", () => {
    pendingConfirmation?.form.querySelector('[type="submit"]')?.focus();
    pendingConfirmation = null;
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
