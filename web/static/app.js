/**
 * MyCal Web Dashboard Client
 * Zero dependencies, pure native ES6+, full real-time reactivity.
 */

// Application State
const savedPeriodState = getSavedPeriodState();

const state = {
  sessions: [],
  types: [],
  statuses: ["Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"],
  config: {},
  lanIPs: [],
  calendars: [],
  activeSplitMode: "none",
  currentPeriod: (savedPeriodState && savedPeriodState.period) ? savedPeriodState.period : "month", // "today", "week", "month", "all", "range", or "day"
  selectedDate: (savedPeriodState && savedPeriodState.selectedDate) ? savedPeriodState.selectedDate : null,    // ISO date string if a single day is selected (YYYY-MM-DD), otherwise null
  rangeStart: (savedPeriodState && savedPeriodState.rangeStart) ? savedPeriodState.rangeStart : null,      // ISO date string (YYYY-MM-DD) for week / month / range
  rangeEnd: (savedPeriodState && savedPeriodState.rangeEnd) ? savedPeriodState.rangeEnd : null,        // ISO date string (YYYY-MM-DD) for week / month / range
  selectedTypes: null, // null means all types visible (no filter constraint)
  selectedStatsTypes: null, // null means all types counted in statistics
  selectedStatuses: null, // null means all statuses visible (no filter constraint)
  selectedStatsStatuses: null, // null means all statuses counted in statistics
  onlyUncounted: false, // true means display only records excluded from statistics
  statusColors: {}, // map of status -> hex color
  allKnownTypes: new Set(),
  allKnownStatuses: new Set(),
  filterCash: "all", // "all", "has_cash", "positive", "negative", "no_cash"
  filterSeries: "all", // "all", "series_only", "single_only"
  filterMinCash: null,
  filterMaxCash: null,
  filterMinDur: null,
  filterMaxDur: null,
  filterTimeFrom: "",
  filterTimeTo: "",
  searchQuery: "",
  focusedId: null,
  calYear: (savedPeriodState && Number.isInteger(savedPeriodState.calYear)) ? savedPeriodState.calYear : new Date().getFullYear(),
  calMonth: (savedPeriodState && Number.isInteger(savedPeriodState.calMonth)) ? savedPeriodState.calMonth : new Date().getMonth(), // 0-based (0 = Jan, 10 = Nov)
  mobileTab: "feed",
  statusPopupTargetId: null,
  contextTargetId: null,
  lastContextMenuPoint: null,
  colorPickerTargetIds: null,
  colorPickerIsBatch: false,

  // Pagination state
  pageSize: localStorage.getItem("mycal_page_size") || "all", // 10, 25, 50, 100, or "all"
  currentPage: 1,

  // Custom Range Modal state
  modalRangeStart: null,
  modalRangeEnd: null,
  dualCalYear: new Date().getFullYear(),
  dualCalMonth: new Date().getMonth(),

  // Yearly View Modal state
  yearViewYear: new Date().getFullYear(),
  yearViewSessions: [],

  // Batch Selection & Operations state
  selectedBatchIds: new Set(),
  isBatchStatusPicker: false,

  // Sorting state
  sortField: localStorage.getItem("mycal_sort_field") || "date",
  sortAsc: localStorage.getItem("mycal_sort_asc") === "true",

  // Per-calendar settings and field visibility
  effectiveConfig: {},
  calendarSettings: null,
  defaultVisibleFields: "",
  activeSettingsTab: "global",

  // Filter Profiles and toggle memory
  filterProfiles: {},
  activeFilterProfile: "",
  prevTypeState: {},
  prevStatusState: {},
  initialLoadDone: false,
};

// ======================== INITIALIZATION ========================

document.addEventListener("DOMContentLoaded", () => {
  const savedTheme = localStorage.getItem("mycal_theme") || "tokyo";
  changeTheme(savedTheme);
  const themeSelect = document.getElementById("themeSelect");
  if (themeSelect) themeSelect.value = savedTheme;

  initLiveClock();
  initGlobalKeyboard();
  initOutsideClickDismiss();
  initPaginationUI();
  initPeriodUI();
  initFormHotkeys();
  switchMobileTab(state.mobileTab || "feed");
  loadInitialData();

  document.querySelectorAll("dialog").forEach(d => {
    d.addEventListener("close", () => {
      const openModals = document.querySelectorAll("dialog[open]");
      if (openModals.length === 0) {
        document.body.classList.remove("modal-open");
      }
    });
  });

  let lastFocusRefreshAt = 0;
  window.addEventListener("focus", () => {
    if (document.querySelector("dialog[open]")) return;
    const now = Date.now();
    if (now - lastFocusRefreshAt < 5000) return;
    lastFocusRefreshAt = now;
    fetchTypes();
    fetchStatuses();
    refreshData();
  });
});

function initFormHotkeys() {
  const sessionModal = document.getElementById("modalSession");
  if (sessionModal) {
    sessionModal.addEventListener("keydown", (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
        e.preventDefault();
        handleSessionFormSubmit();
      }
    });
  }
}

function initLiveClock() {
  const clockEl = document.getElementById("liveClock");
  function tick() {
    const now = new Date();
    clockEl.textContent = now.toLocaleTimeString("ru-RU");
  }
  tick();
  setInterval(tick, 1000);
}

function initPaginationUI() {
  const savedSize = localStorage.getItem("mycal_page_size") || "all";
  state.pageSize = savedSize;
  document.querySelectorAll(".size-pill").forEach(p => {
    p.classList.toggle("active", p.dataset.size === String(savedSize));
  });
}

function initPeriodUI() {
  syncPeriodButtons();
}

async function loadInitialData() {
  await Promise.all([fetchLocale(), fetchTypes(), fetchStatuses(), fetchConfig(), fetchFilterProfiles()]);

  let restored = false;
  let savedFilter = (state.config && state.config.last_filter) ? state.config.last_filter : null;
  if (!savedFilter) {
    try {
      const raw = localStorage.getItem("mycal_last_filter");
      if (raw) savedFilter = JSON.parse(raw);
    } catch (e) {}
  }

  if (savedFilter) {
    restored = restoreSavedFilter(savedFilter);
  }

  if (!restored) {
    restoreSavedPeriod({ skipRefresh: true });
  }

  state.initialLoadDone = true;
  await refreshData();
}

async function reloadAll() {
  state.searchQuery = "";
  const searchInput = document.getElementById("topSearchInput");
  if (searchInput) searchInput.value = "";
  restoreSavedPeriod();
}

window.I18N = {};

async function fetchLocale(lang) {
  try {
    const url = lang ? `/api/locale?lang=${encodeURIComponent(lang)}` : `/api/locale`;
    const data = await apiFetch(url);
    if (data && data.ok) {
      window.I18N = data.strings || {};
      state.languages = Array.isArray(data.available) ? data.available : [];
      state.currentLanguage = data.lang || "ru";
    }
  } catch (err) {
    console.warn("Could not load locale:", err);
  }
}

function t(key, fallback) {
  if (window.I18N && typeof window.I18N[key] === "string" && window.I18N[key].trim() !== "") {
    return window.I18N[key];
  }
  return fallback !== undefined ? fallback : key;
}

function showToast(message, type = "info", durationMs = 4000) {
  const container = document.getElementById("toastContainer");
  if (!container) return;
  const item = document.createElement("div");
  item.className = `toast-item toast-${type}`;
  const icon = type === "error" ? "✕" : type === "success" ? "✓" : type === "warning" ? "⚠" : "ℹ";
  const iconSpan = document.createElement("span");
  iconSpan.textContent = icon;
  iconSpan.style.fontWeight = "700";
  const textSpan = document.createElement("span");
  textSpan.style.flex = "1";
  textSpan.textContent = String(message || "");
  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "toast-close-btn";
  closeBtn.setAttribute("aria-label", "Закрыть уведомление");
  closeBtn.textContent = "✕";

  const dismiss = () => {
    if (item.classList.contains("toast-hiding")) return;
    item.classList.add("toast-hiding");
    setTimeout(() => item.remove(), 200);
  };
  closeBtn.addEventListener("click", dismiss);

  item.appendChild(iconSpan);
  item.appendChild(textSpan);
  item.appendChild(closeBtn);
  container.appendChild(item);

  if (durationMs > 0) {
    setTimeout(dismiss, durationMs);
  }
}

let confirmModalResolver = null;

function openConfirmModal({ title = "Подтверждение", message = "", confirmLabel = "Подтвердить", danger = false }) {
  return new Promise((resolve) => {
    const modal = document.getElementById("modalConfirm");
    if (!modal) {
      resolve(false);
      return;
    }
    if (confirmModalResolver) {
      confirmModalResolver(false);
      confirmModalResolver = null;
    }
    confirmModalResolver = resolve;

    const titleEl = document.getElementById("confirmModalTitle");
    const msgEl = document.getElementById("confirmModalMessage");
    const okBtn = document.getElementById("confirmModalOkBtn");
    if (titleEl) titleEl.textContent = title;
    if (msgEl) msgEl.textContent = message;
    if (okBtn) {
      okBtn.textContent = confirmLabel;
      okBtn.className = danger ? "btn btn-danger" : "btn btn-primary";
    }
    const onNativeClose = () => {
      modal.removeEventListener("close", onNativeClose);
      if (confirmModalResolver) {
        const res = confirmModalResolver;
        confirmModalResolver = null;
        res(false);
      }
    };
    modal.addEventListener("close", onNativeClose);
    openModal("modalConfirm");
  });
}

function resolveConfirmModal(accepted) {
  const res = confirmModalResolver;
  confirmModalResolver = null;
  closeModal("modalConfirm");
  if (res) res(!!accepted);
}

function openPromptModal(opts) {
  return new Promise((resolve) => {
    const modal = document.getElementById("modalInAppInput");
    if (!modal) {
      resolve(null);
      return;
    }
    let settled = false;
    const finish = (val) => {
      if (settled) return;
      settled = true;
      modal.removeEventListener("close", onCancel);
      resolve(val);
    };
    const onCancel = () => finish(null);
    modal.addEventListener("close", onCancel);
    openInAppInputModal({
      ...opts,
      onConfirm: (val) => finish(val),
    });
  });
}

async function downloadLocaleTemplate() {
  const baseLang = document.getElementById("cfgLanguage")?.value || state.currentLanguage || "ru";
  const code = await openPromptModal({
    title: "Шаблон перевода",
    label: "2-буквенный код нового языка (например: de, fr, es, it):",
    initialValue: "custom",
    placeholder: "de",
  });
  if (!code) return;
  const cleanCode = code.trim().toLowerCase().replace(/[^a-z0-9_-]/g, "");
  if (!cleanCode) {
    showToast("Недопустимый код языка", "warning");
    return;
  }
  const nameRaw = await openPromptModal({
    title: "Название языка",
    label: "Введите отображаемое название языка:",
    initialValue: cleanCode.toUpperCase(),
    placeholder: "Deutsch",
  });
  if (nameRaw === null) return;
  const name = (nameRaw || cleanCode.toUpperCase()).trim() || cleanCode.toUpperCase();
  const url = `/api/locale/template?base=${encodeURIComponent(baseLang)}&code=${encodeURIComponent(cleanCode)}&name=${encodeURIComponent(name)}`;
  const a = document.createElement("a");
  a.href = url;
  a.download = `mycal_locale--${cleanCode}.json`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
}

// ======================== API CLIENT ========================

async function apiFetch(endpoint, options = {}) {
  try {
    const res = await fetch(endpoint, {
      headers: { "Content-Type": "application/json" },
      ...options,
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({ error: res.statusText }));
      throw new Error(err.error || `HTTP ${res.status}`);
    }
    return await res.json();
  } catch (err) {
    if (err && err.name !== "AbortError") {
      console.error("API Error:", err);
    }
    throw err;
  }
}

async function fetchTypes() {
  try {
    const data = await apiFetch("/api/types");
    state.types = data.types || [];
    state.types.forEach(t => state.allKnownTypes.add(t));
    renderTypesFilter();
    updateTypeDatalist();
    updateTypeSelect();
  } catch (e) {
    console.warn("Could not load types:", e);
  }
}

async function fetchStatuses() {
  try {
    const data = await apiFetch("/api/statuses");
    if (data.statuses && data.statuses.length > 0) {
      state.statuses = data.statuses;
      data.statuses.forEach(s => state.allKnownStatuses.add(s));
    }
    if (data.colors) {
      state.statusColors = { ...state.statusColors, ...data.colors };
    }
    updateStatusSelect();
    renderStatusesFilter();
  } catch (e) {
    console.warn("Could not load statuses:", e);
  }
}

async function fetchConfig() {
  try {
    const data = await apiFetch("/api/config");
    state.config = data.config || {};
    state.effectiveConfig = data.effective_config || data.config || {};
    state.calendarSettings = data.calendar_settings || null;
    state.defaultVisibleFields = data.default_visible_fields || "";
    if (state.config.status_colors) {
      state.statusColors = { ...state.statusColors, ...state.config.status_colors };
    }
    if (state.effectiveConfig && state.effectiveConfig.status_colors) {
      state.statusColors = { ...state.statusColors, ...state.effectiveConfig.status_colors };
    }
    state.lanIPs = Array.isArray(data.lan_ips) ? data.lan_ips : [];
    state.calendars = Array.isArray(data.calendars) ? data.calendars : [];
    state.activeSplitMode = data.active_split_mode || state.config.split_mode || "none";
    state.version = data.version || "";
    const verEl = document.getElementById("appVersion");
    if (verEl && state.version) {
      verEl.textContent = state.version;
    }
    const effTheme = state.effectiveConfig.theme || state.config.theme;
    if (effTheme) {
      changeTheme(effTheme, true);
    }
    renderCalendarSelect();
    updateFeedGridTemplate();
    updateSortHeadersUI();
    updateNamesDatalist();
    const defaultMode = state.config.default_mode || "cli";
    if (document.getElementById("cfgDefaultMode")) {
      document.getElementById("cfgDefaultMode").value = defaultMode;
    }
    if (document.getElementById("cfgWebPort")) {
      document.getElementById("cfgWebPort").value = state.config.web_port || 8080;
    }
    if (document.getElementById("cfgWebLAN")) {
      document.getElementById("cfgWebLAN").value = state.config.web_lan ? "true" : "false";
    }
    updateLANUrlsHint();
    document.getElementById("cfgDefaultDuration").value = state.config.default_duration || 60;
    if (document.getElementById("cfgDurationUnit")) {
      document.getElementById("cfgDurationUnit").value = state.config.duration_unit || "min";
    }
    document.getElementById("cfgDateCheckMode").value = state.config.date_check_mode || "";
    document.getElementById("cfgAskConflict").value = state.config.ask_on_conflict ? "true" : "false";
    if (document.getElementById("cfgDefaultType")) {
      const select = document.getElementById("cfgDefaultType");
      const currentVal = state.config.default_type || "";
      select.innerHTML = '<option value="">(Автоматически / первая доступная)</option>';
      (state.types || []).forEach(t => {
        const opt = document.createElement("option");
        opt.value = t;
        opt.textContent = t;
        select.appendChild(opt);
      });
      select.value = currentVal;
    }
    if (document.getElementById("cfgSplitMode")) {
      document.getElementById("cfgSplitMode").value = state.activeSplitMode || state.config.split_mode || "none";
    }
    if (document.getElementById("cfgSilentAddNames")) {
      document.getElementById("cfgSilentAddNames").value = state.config.silent_add_names ? "true" : "false";
    }
    if (document.getElementById("cfgUseSystemDate")) {
      document.getElementById("cfgUseSystemDate").value = state.config.use_system_date !== false ? "true" : "false";
    }
    if (document.getElementById("cfgCustomDate")) {
      document.getElementById("cfgCustomDate").value = state.config.custom_date || toISODate(new Date());
    }
    if (document.getElementById("cfgDataPath")) {
      document.getElementById("cfgDataPath").value = state.config.data_path || "";
    }
    if (document.getElementById("cfgTUIDefaultPeriod")) {
      document.getElementById("cfgTUIDefaultPeriod").value = state.config.tui_default_period || "today";
    }
    applySettingModesVisibility();
  } catch (e) {
    console.warn("Could not load config:", e);
  }
}

let refreshAbortCtrl = null;
let refreshSeq = 0;

async function refreshData() {
  const feed = document.getElementById("sessionFeed");
  const prevScrollTop = feed ? feed.scrollTop : 0;
  if (feed) {
    if (!state.initialLoadDone && feed.children.length === 0) {
      feed.innerHTML = '<div class="loading-state">Загрузка записей...</div>';
    } else {
      feed.classList.add("is-loading");
    }
  }

  if (refreshAbortCtrl) {
    refreshAbortCtrl.abort();
  }
  const ctrl = new AbortController();
  refreshAbortCtrl = ctrl;
  const seq = ++refreshSeq;

  try {
    const params = new URLSearchParams();
    if (state.currentPeriod === "day" && state.selectedDate) {
      params.set("date", state.selectedDate);
    } else if (state.currentPeriod === "range" && state.rangeStart && state.rangeEnd) {
      params.set("start", state.rangeStart);
      params.set("end", state.rangeEnd);
    } else if (state.currentPeriod === "today") {
      params.set("period", "today");
    } else if (state.currentPeriod === "week") {
      params.set("period", "week");
    } else if (state.currentPeriod === "month") {
      params.set("period", "month");
      const midMonth = new Date(state.calYear, state.calMonth, 15);
      params.set("ref", toISODate(midMonth));
    } else if (state.currentPeriod === "all") {
      params.set("period", "all");
    } else if (state.selectedDate) {
      params.set("date", state.selectedDate);
    } else {
      params.set("period", "all");
    }

    if (state.selectedTypes !== null) {
      params.set("multi", "1");
      if (state.selectedTypes.size === 0) {
        params.set("type", "__none__");
      } else {
        state.selectedTypes.forEach(t => params.append("type", t));
      }
      if (state.selectedStatsTypes === null) {
        params.set("stats_type", "__all__");
      }
    }

    if (state.selectedStatsTypes !== null) {
      params.set("multi", "1");
      if (state.selectedStatsTypes.size === 0) {
        params.set("stats_type", "__none__");
      } else {
        state.selectedStatsTypes.forEach(t => params.append("stats_type", t));
      }
    }

    if (state.selectedStatuses !== null) {
      params.set("multi", "1");
      if (state.selectedStatuses.size === 0) {
        params.set("status", "__none__");
      } else {
        state.selectedStatuses.forEach(st => params.append("status", st));
      }
      if (state.selectedStatsStatuses === null) {
        params.set("stats_status", "__all__");
      }
    }

    if (state.selectedStatsStatuses !== null) {
      params.set("multi", "1");
      if (state.selectedStatsStatuses.size === 0) {
        params.set("stats_status", "__none__");
      } else {
        state.selectedStatsStatuses.forEach(st => params.append("stats_status", st));
      }
    }

    if (state.onlyUncounted) {
      params.set("only_uncounted", "true");
    }

    if (state.filterCash && state.filterCash !== "all") {
      params.set("cash_mode", state.filterCash);
      if (state.filterCash === "has_cash") {
        params.set("has_cash", "true");
      } else if (state.filterCash === "no_cash") {
        params.set("has_cash", "false");
      }
    }

    if (state.filterMinCash !== null && state.filterMinCash !== undefined && state.filterMinCash !== "") {
      params.set("min_cash", state.filterMinCash);
    }
    if (state.filterMaxCash !== null && state.filterMaxCash !== undefined && state.filterMaxCash !== "") {
      params.set("max_cash", state.filterMaxCash);
    }

    if (state.filterSeries === "series_only") {
      params.set("series", "series_only");
    } else if (state.filterSeries === "single_only") {
      params.set("series", "single_only");
    }

    if (state.filterMinDur !== null && state.filterMinDur !== undefined && state.filterMinDur !== "") {
      params.set("min_dur", state.filterMinDur);
    }
    if (state.filterMaxDur !== null && state.filterMaxDur !== undefined && state.filterMaxDur !== "") {
      params.set("max_dur", state.filterMaxDur);
    }

    if (state.filterTimeFrom) {
      params.set("time_from", state.filterTimeFrom);
    }
    if (state.filterTimeTo) {
      params.set("time_to", state.filterTimeTo);
    }

    if (state.searchQuery) {
      params.set("q", state.searchQuery);
    }

    const data = await apiFetch(`/api/sessions?${params.toString()}`, { signal: ctrl.signal });
    if (seq !== refreshSeq) return;
    state.sessions = data.sessions || [];
    state.canUndo = !!data.can_undo;
    state.undoDesc = data.undo_desc || "";
    const btnUndo = document.getElementById("btnUndo");
    if (btnUndo) {
      btnUndo.disabled = !state.canUndo;
      btnUndo.title = state.canUndo
        ? `Отменить: ${state.undoDesc} (z / Ctrl+Z)`
        : "Нет действий для отмены (z / Ctrl+Z)";
    }
    updateNamesDatalist();

    renderFeed();
    if (feed) feed.scrollTop = prevScrollTop;
    renderMiniCalendar();
    syncPeriodButtons();
    renderStats(data);
    renderFiltersSidebar();
    renderActiveFiltersBar();
    if (state.initialLoadDone) {
      persistWebFilterState();
    }

    // Keep focused session active or focus first
    if (state.sessions.length > 0) {
      if (!state.focusedId || !state.sessions.find(s => s.id === state.focusedId)) {
        setFocusedSession(state.sessions[0].id);
      } else {
        setFocusedSession(state.focusedId);
      }
    } else {
      clearInspector();
    }
  } catch (e) {
    if (e && e.name === "AbortError") return;
    if (seq !== refreshSeq) return;
    if (feed) {
      feed.innerHTML = `<div class="empty-feed-hint" style="color: var(--accent-red);">Ошибка загрузки: ${escapeHtml(e.message)}</div>`;
    }
  } finally {
    if (seq === refreshSeq && feed) {
      feed.classList.remove("is-loading");
    }
  }
}

// ======================== RENDER FUNCTIONS & SORTING ========================

function formatRowDate(id) {
  if (!id || id.length < 8) return "";
  const yyyy = id.slice(0, 4);
  const mm = id.slice(4, 6);
  const dd = id.slice(6, 8);
  return `${dd}.${mm}.${yyyy}`;
}

function formatDuration(duration, unit) {
  const dur = duration || 0;
  const u = unit || (state.config && state.config.duration_unit) || "min";
  if (u === "hours") {
    if (dur % 60 === 0) {
      return `${dur / 60} ч`;
    }
    const h = dur / 60;
    return `${h.toFixed(1)} ч`;
  }
  return `${dur} мин`;
}

function sortSessionsList(sessions, field, asc) {
  const list = [...sessions];
  list.sort((a, b) => {
    const dA = a.id && a.id.length >= 8 ? `${a.id.slice(0,4)}-${a.id.slice(4,6)}-${a.id.slice(6,8)}` : (a.date || "");
    const dB = b.id && b.id.length >= 8 ? `${b.id.slice(0,4)}-${b.id.slice(4,6)}-${b.id.slice(6,8)}` : (b.date || "");
    const tA = a.time || "";
    const tB = b.time || "";

    switch (field) {
      case "date":
        // Rule: Time within date is ALWAYS ascending!
        if (dA === dB) {
          return tA.localeCompare(tB);
        }
        return asc ? dA.localeCompare(dB) : dB.localeCompare(dA);

      case "time":
        if (tA !== tB) {
          return asc ? tA.localeCompare(tB) : tB.localeCompare(tA);
        }
        if (dA !== dB) return dB.localeCompare(dA);
        return (a.name || "").localeCompare(b.name || "", "ru");

      case "name": {
        const nA = (a.name || "").trim().toLowerCase();
        const nB = (b.name || "").trim().toLowerCase();
        if (nA !== nB) {
          return asc ? nA.localeCompare(nB, "ru") : nB.localeCompare(nA, "ru");
        }
        if (dA !== dB) return dB.localeCompare(dA);
        return tA.localeCompare(tB);
      }

      case "type": {
        const tpA = (a.type || "").trim().toLowerCase();
        const tpB = (b.type || "").trim().toLowerCase();
        if (tpA !== tpB) {
          return asc ? tpA.localeCompare(tpB, "ru") : tpB.localeCompare(tpA, "ru");
        }
        if (dA !== dB) return dB.localeCompare(dA);
        return tA.localeCompare(tB);
      }

      case "duration": {
        const durA = a.duration || 0;
        const durB = b.duration || 0;
        if (durA !== durB) {
          return asc ? durA - durB : durB - durA;
        }
        if (dA !== dB) return dB.localeCompare(dA);
        return tA.localeCompare(tB);
      }

      case "cash": {
        const cA = a.cash || 0;
        const cB = b.cash || 0;
        if (cA !== cB) {
          return asc ? cA - cB : cB - cA;
        }
        if (dA !== dB) return dB.localeCompare(dA);
        return tA.localeCompare(tB);
      }

      case "status": {
        const sA = (a.status || "").trim().toLowerCase();
        const sB = (b.status || "").trim().toLowerCase();
        if (sA !== sB) {
          return asc ? sA.localeCompare(sB, "ru") : sB.localeCompare(sA, "ru");
        }
        if (dA !== dB) return dB.localeCompare(dA);
        return tA.localeCompare(tB);
      }

      default:
        if (dA === dB) return tA.localeCompare(tB);
        return asc ? dA.localeCompare(dB) : dB.localeCompare(dA);
    }
  });
  return list;
}

function setSort(field) {
  if (state.sortField === field) {
    state.sortAsc = !state.sortAsc;
  } else {
    state.sortField = field;
    if (field === "date" || field === "duration" || field === "cash") {
      state.sortAsc = false;
    } else {
      state.sortAsc = true;
    }
  }
  localStorage.setItem("mycal_sort_field", state.sortField);
  localStorage.setItem("mycal_sort_asc", String(state.sortAsc));
  renderFeed();
}

function onMobileSortChange(val) {
  if (!val) return;
  const parts = val.split("_");
  const field = parts[0] === "dur" ? "duration" : parts[0];
  const asc = parts[1] === "asc";
  state.sortField = field;
  state.sortAsc = asc;
  localStorage.setItem("mycal_sort_field", state.sortField);
  localStorage.setItem("mycal_sort_asc", String(state.sortAsc));
  renderFeed();
}

function getEffectiveConfig() {
  return (state.effectiveConfig && Object.keys(state.effectiveConfig).length > 0)
    ? state.effectiveConfig
    : (state.config || {});
}

function isFieldVisible(key) {
  const eff = getEffectiveConfig();
  const raw = eff.visible_fields || eff.VisibleFields;
  if (!raw || typeof raw !== "string" || !raw.trim()) {
    return true; // All fields visible by default
  }
  const low = key.toLowerCase();
  const parts = raw.split(";").map(s => s.trim().toLowerCase()).filter(Boolean);
  if (parts.length === 0) return true;

  if (low === "date" || low === "дата") return parts.includes("дата") || parts.includes("date");
  if (low === "time" || low === "время") return parts.includes("время") || parts.includes("time");
  if (low === "name" || low === "наименование" || low === "название") {
    return parts.includes("наименование") || parts.includes("название") || parts.includes("name");
  }
  if (low === "type" || low === "категория" || low === "тип") {
    return parts.includes("категория") || parts.includes("тип") || parts.includes("type");
  }
  if (low === "duration" || low === "длительность" || low === "время_работы" || low === "dur") {
    return parts.includes("длительность") || parts.includes("duration");
  }
  if (low === "status" || low === "статус") return parts.includes("статус") || parts.includes("status");
  if (low === "cash" || low === "кэш" || low === "оплата") {
    return parts.includes("кэш") || parts.includes("оплата") || parts.includes("cash");
  }
  if (low === "notes" || low === "заметка" || low === "комментарий" || low === "коммент") {
    return parts.includes("заметка") || parts.includes("комментарий") || parts.includes("notes") || parts.includes("comment");
  }
  return parts.includes(low);
}

function updateFeedGridTemplate() {
  const cols = ["24px", "16px"];
  if (isFieldVisible("date")) cols.push("78px");
  if (isFieldVisible("time")) cols.push("50px");
  cols.push("minmax(130px, 1fr)");
  if (isFieldVisible("type")) cols.push("115px");
  if (isFieldVisible("duration")) cols.push("58px");
  if (isFieldVisible("cash")) cols.push("72px");
  if (isFieldVisible("status")) cols.push("95px");
  cols.push("28px");

  const templateStr = cols.join(" ");
  document.documentElement.style.setProperty("--feed-grid-template", templateStr);
}

function updateSortHeadersUI() {
  updateFeedGridTemplate();
  const fields = ["date", "time", "name", "type", "duration", "cash", "status"];
  for (const f of fields) {
    const btn = document.querySelector(`.th-col[data-sort="${f}"]`);
    const arrow = document.getElementById(`sortArrow-${f}`);
    if (btn) {
      btn.style.display = isFieldVisible(f) ? "" : "none";
      if (state.sortField === f) {
        btn.classList.add("active");
        if (arrow) {
          arrow.textContent = state.sortAsc ? "▲" : "▼";
          arrow.style.opacity = "1";
        }
      } else {
        btn.classList.remove("active");
        if (arrow) {
          arrow.textContent = "";
          arrow.style.opacity = "0.3";
        }
      }
    }
  }

  const mobileSelect = document.getElementById("mobileSortSelect");
  if (mobileSelect) {
    for (const opt of mobileSelect.options) {
      const parts = opt.value.split("_");
      const f = parts[0] === "dur" ? "duration" : parts[0];
      opt.style.display = isFieldVisible(f) ? "" : "none";
    }
    const val = `${state.sortField === "duration" ? "dur" : state.sortField}_${state.sortAsc ? "asc" : "desc"}`;
    for (const opt of mobileSelect.options) {
      if (opt.value === val) {
        mobileSelect.value = val;
        break;
      }
    }
  }
}

function sanitizeHexColor(hex) {
  if (!hex || typeof hex !== "string") return "";
  let h = hex.trim().replace(/^#/, "");
  if (h.length === 3 && /^[0-9a-fA-F]{3}$/.test(h)) {
    h = h.split("").map(c => c + c).join("");
  }
  if (!/^[0-9a-fA-F]{6}$/.test(h)) return "";
  return "#" + h.toLowerCase();
}

function hexToRgba(hex, alpha) {
  const safe = sanitizeHexColor(hex);
  if (!safe) return `rgba(255, 255, 255, ${alpha})`;
  const h = safe.slice(1);
  const r = parseInt(h.substring(0, 2), 16);
  const g = parseInt(h.substring(2, 4), 16);
  const b = parseInt(h.substring(4, 6), 16);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

function renderSessionRowHTML(s) {
  const isSelected = s.id === state.focusedId;
  const isBatchChecked = state.selectedBatchIds.has(s.id);
  const statusClass = getStatusClass(s.status);
  const statusLabel = s.status ? s.status : "~пусто~";
  const repeatIcon = s.series_id ? '<span class="row-repeat-icon" title="Повторяющаяся серия">↻</span>' : '';
  const isNegative = s.cash < 0;
  const cashBadge = (s.cash !== undefined && s.cash !== 0)
    ? `<span class="row-cash ${isNegative ? 'cash-negative' : ''}" title="Кэш: ${formatCash(s.cash)}">${formatCash(s.cash)}</span>`
    : `<span class="row-cash row-cash-empty" aria-hidden="true"></span>`;
  const dateStr = formatRowDate(s.id);

  const showDate = isFieldVisible("date");
  const showTime = isFieldVisible("time");
  const showType = isFieldVisible("type");
  const showDur = isFieldVisible("duration");
  const showCash = isFieldVisible("cash");
  const showStatus = isFieldVisible("status");
  const showNotes = isFieldVisible("notes");

  const noteSnippet = (showNotes && s.notes)
    ? `<span class="row-note-preview" style="display: block; font-size: 0.74rem; color: var(--text-dim); overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">${escapeHtml(s.notes)}</span>`
    : '';

  // Ambient backlight / color styling
  let rowStyle = "";
  let backlightClass = "";
  const safeColor = sanitizeHexColor(s.color);
  if (safeColor) {
    backlightClass = "has-backlight";
    rowStyle = `border-left-color: ${safeColor} !important; background: linear-gradient(90deg, ${hexToRgba(safeColor, 0.16)}, transparent 65%);`;
  }

  // No stats badge
  const noStatsBadge = s.no_stats
    ? `<span class="row-nostats-icon" title="Не учитывается в статистике" style="color: var(--accent-orange); font-size: 0.75rem; margin-left: 4px; font-weight: bold; cursor: help;">⊘</span>`
    : '';

  // Custom status color
  const customStatusColor = sanitizeHexColor((s.status && state.statusColors && state.statusColors[s.status]) || '');
  const statusStyle = customStatusColor
    ? `style="border-color: ${customStatusColor}; color: ${customStatusColor}; background: ${hexToRgba(customStatusColor, 0.15)};"`
    : '';

  return `
    <div class="session-row ${isSelected ? 'selected' : ''} ${isBatchChecked ? 'batch-selected' : ''} ${backlightClass}" 
         data-id="${s.id}" 
         style="${rowStyle}"
         onclick="onRowClick('${s.id}')"
         ondblclick="onRowDblClick('${s.id}')"
         oncontextmenu="onRowContextMenu(event, '${s.id}')">
      <label class="row-check-label" onclick="event.stopPropagation()">
        <input type="checkbox" class="row-check" data-id="${s.id}" ${isBatchChecked ? 'checked' : ''} onchange="onToggleRowSelect(event, '${s.id}')">
      </label>
      <span class="row-cursor">${isSelected ? '▶' : ''}</span>
      <span class="row-date" title="${dateStr}" ${showDate ? '' : 'style="display:none;"'}>${dateStr}</span>
      <span class="row-time" ${showTime ? '' : 'style="display:none;"'}>${s.time || '--:--'}</span>
      <span class="row-name" title="${escapeHtml(s.name)}">
        ${escapeHtml(s.name)}
        ${repeatIcon}
        ${noStatsBadge}
        ${noteSnippet}
      </span>
      <div class="row-meta">
        <span class="row-type" title="${escapeHtml(s.type || '(без типа)')}" ${showType ? '' : 'style="display:none;"'}>
          ${escapeHtml(s.type || '—')}
        </span>
        <span class="row-duration" ${showDur ? '' : 'style="display:none;"'}>${formatDuration(s.duration)}</span>
        ${showCash ? cashBadge : '<span class="row-cash" style="display:none;"></span>'}
      </div>
      <div class="row-status-wrap" ${showStatus ? '' : 'style="display:none;"'}>
        <span class="status-pill ${statusClass}" 
              ${statusStyle}
              onclick="onStatusPillClick(event, '${s.id}')" 
              title="Нажмите, чтобы изменить статус">
          ${escapeHtml(statusLabel)}
        </span>
      </div>
      <button type="button" class="row-more-btn" onclick="onRowContextMenu(event, '${s.id}')" title="Меню действий">⋮</button>
    </div>
  `;
}

function renderFeed() {
  const feed = document.getElementById("sessionFeed");
  const counter = document.getElementById("feedCounter");
  const title = document.getElementById("feedTitle");

  counter.textContent = `${state.sessions.length} записей`;

  if (state.selectedDate) {
    title.textContent = `Записи за ${formatISODate(state.selectedDate)}`;
  } else if (state.currentPeriod === "range" && state.rangeStart && state.rangeEnd) {
    title.textContent = `Записи с ${formatISODate(state.rangeStart)} по ${formatISODate(state.rangeEnd)}`;
  } else {
    switch (state.currentPeriod) {
      case "today": title.textContent = "Записи на сегодня"; break;
      case "week": title.textContent = "Записи за эту неделю"; break;
      case "month": {
        const monthNames = [
          "январь", "февраль", "март", "апрель", "май", "июнь",
          "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"
        ];
        title.textContent = `Записи за ${monthNames[state.calMonth]} ${state.calYear} г.`;
        break;
      }
      case "all": title.textContent = "Все записи календаря"; break;
      default: title.textContent = "Список записей";
    }
  }

  updateSortHeadersUI();

  if (state.sessions.length === 0) {
    const pagerEl = document.getElementById("feedPager");
    if (pagerEl) pagerEl.style.display = "none";

    const activeFilters = typeof getActiveFiltersCount === "function" ? getActiveFiltersCount() : 0;
    if (activeFilters > 0) {
      feed.innerHTML = `
        <div class="empty-feed-hint">
          <div style="font-size: 2rem; margin-bottom: 8px;">🔍</div>
          <div>По активным фильтрам (${activeFilters}) записей не найдено.</div>
          <div style="margin-top: 12px; display: flex; gap: 8px; justify-content: center; flex-wrap: wrap;">
            <button type="button" class="btn btn-primary" onclick="clearAllFilters()">✕ Сбросить фильтры</button>
            <button type="button" class="btn btn-secondary" onclick="openAddModal()">+ Добавить запись</button>
          </div>
        </div>
      `;
    } else {
      feed.innerHTML = `
        <div class="empty-feed-hint">
          <div style="font-size: 2rem; margin-bottom: 8px;">📭</div>
          <div>В выбранном периоде записей не найдено.</div>
          <div style="margin-top: 10px;">
            <button type="button" class="btn btn-primary" onclick="openAddModal()">+ Добавить запись</button>
          </div>
        </div>
      `;
    }
    updateBatchUI();
    return;
  }

  // 1. Sort sessions according to current sortField and sortAsc
  const sortedSessions = sortSessionsList(state.sessions, state.sortField, state.sortAsc);

  // 2. Paginate over sorted list
  const totalItems = sortedSessions.length;
  let itemsToRender = sortedSessions;
  const pagerEl = document.getElementById("feedPager");
  const pagerInfo = document.getElementById("pagerInfo");
  const pagerPrev = document.getElementById("pagerPrevBtn");
  const pagerNext = document.getElementById("pagerNextBtn");

  if (state.pageSize !== "all" && totalItems > 0) {
    const size = parseInt(state.pageSize, 10);
    const totalPages = Math.max(1, Math.ceil(totalItems / size));
    if (state.currentPage > totalPages) state.currentPage = totalPages;
    if (state.currentPage < 1) state.currentPage = 1;

    const startIdx = (state.currentPage - 1) * size;
    const endIdx = Math.min(startIdx + size, totalItems);
    itemsToRender = sortedSessions.slice(startIdx, endIdx);

    if (pagerEl) {
      pagerEl.style.display = "flex";
      pagerInfo.textContent = `Стр. ${state.currentPage} из ${totalPages} (${startIdx + 1}–${endIdx} из ${totalItems})`;
      pagerPrev.disabled = state.currentPage <= 1;
      pagerNext.disabled = state.currentPage >= totalPages;
    }
  } else {
    if (pagerEl) {
      pagerEl.style.display = "none";
    }
  }

  // 3. Render items: if sorted by Date, show date group headers; otherwise render in pure sorted order
  let html = "";
  if (state.sortField === "date") {
    const groups = new Map();
    for (const s of itemsToRender) {
      const d = s.id && s.id.length >= 8 ? `${s.id.slice(0,4)}-${s.id.slice(4,6)}-${s.id.slice(6,8)}` : "Без даты";
      if (!groups.has(d)) {
        groups.set(d, []);
      }
      groups.get(d).push(s);
    }

    const showDurHeader = isFieldVisible("duration");
    for (const [dateStr, list] of groups.entries()) {
      let summaryText = `${list.length} зап.`;
      if (showDurHeader) {
        const dayTotalMin = list.reduce((sum, item) => sum + (item.no_stats ? 0 : (item.duration || 0)), 0);
        const dayHours = (dayTotalMin / 60).toFixed(1);
        summaryText += ` • ${dayHours} ч`;
      }

      html += `
        <div class="date-header">
          <span>${formatDateHeader(dateStr)}</span>
          <div class="date-header-line"></div>
          <span class="date-header-summary">${summaryText}</span>
        </div>
      `;

      for (const s of list) {
        html += renderSessionRowHTML(s);
      }
    }
  } else {
    for (const s of itemsToRender) {
      html += renderSessionRowHTML(s);
    }
  }

  feed.innerHTML = html;
  updateBatchUI();
}

function getAllAvailableTypes() {
  (state.types || []).forEach(t => state.allKnownTypes.add(t));
  state.sessions.forEach(s => {
    if (s.type && s.type.trim() !== "") state.allKnownTypes.add(s.type);
  });
  const allTypes = Array.from(state.allKnownTypes);
  if (state.sessions.some(s => !s.type || s.type.trim() === "") || allTypes.length === 0) {
    if (!allTypes.includes("(без типа)")) {
      allTypes.push("(без типа)");
    }
  }
  return allTypes;
}

function getAllAvailableStatuses() {
  const defaultStatuses = ["Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"];
  defaultStatuses.forEach(st => state.allKnownStatuses.add(st));
  (state.statuses || []).forEach(st => state.allKnownStatuses.add(st));
  state.sessions.forEach(s => {
    if (s.status && s.status.trim() !== "") state.allKnownStatuses.add(s.status);
  });
  const allStatuses = Array.from(state.allKnownStatuses);
  if (state.sessions.some(s => !s.status || s.status.trim() === "")) {
    if (!allStatuses.includes("(без статуса)")) {
      allStatuses.push("(без статуса)");
    }
  }
  return allStatuses;
}

function isTypeSelected(t) {
  if (state.selectedTypes === null) return true;
  return state.selectedTypes.has(t);
}

function isTypeCounted(t) {
  if (state.selectedStatsTypes === null) return true;
  return state.selectedStatsTypes.has(t);
}

function isStatusSelected(st) {
  if (state.selectedStatuses === null) return true;
  return state.selectedStatuses.has(st);
}

function isStatusCounted(st) {
  if (state.selectedStatsStatuses === null) return true;
  return state.selectedStatsStatuses.has(st);
}

function renderTypesFilter() {
  const container = document.getElementById("typesFilterList");
  if (!container) return;

  const allTypes = getAllAvailableTypes();
  if (allTypes.length === 0) {
    container.innerHTML = '<div style="color: var(--text-dim); font-size: 0.76rem; padding: 4px;">Типы не заданы</div>';
    return;
  }

  const noneShown = state.selectedTypes !== null && state.selectedTypes.size === 0;
  const anyShown = !noneShown;

  const noneCounted = state.selectedStatsTypes !== null && state.selectedStatsTypes.size === 0;
  const anyCounted = !noneCounted;

  let html = `
    <div class="filter-row-col-headers">
      <span class="cb-icons-group">
        <span class="cb-icon header-cb ${anyShown ? '' : 'unchecked'}" 
              onclick="toggleAllTypesShowHeader()" 
              title="${anyShown ? 'Снять показ со всех типов' : 'Включить показ всех типов'}">${anyShown ? '[✓]' : '[ ]'}</span>
        <span class="cb-stats-icon header-cb ${anyCounted ? 'active' : 'unchecked'}" 
              onclick="toggleAllTypesStatsHeader()" 
              title="${anyCounted ? 'Исключить все типы из учёта в статистике' : 'Включить учёт всех типов в статистике'}">${anyCounted ? '[#]' : '[ ]'}</span>
      </span>
      <span style="flex:1; padding-left: 2px;">Тип</span>
    </div>
  `;
  for (const t of allTypes) {
    const isShown = isTypeSelected(t);
    const isCounted = isTypeCounted(t);
    let count = 0;
    if (t === "(без типа)") {
      count = state.sessions.filter(s => !s.type || s.type.trim() === "").length;
    } else {
      count = state.sessions.filter(s => s.type && s.type.toLowerCase() === t.toLowerCase()).length;
    }

    html += `
      <div class="type-filter-row ${isShown ? '' : 'dimmed'}" data-name="${escapeHtml(t)}" onclick="toggleTypeRow(this.dataset.name)">
        <span class="cb-icons-group">
          <span class="cb-icon ${isShown ? '' : 'unchecked'}" 
                onclick="event.stopPropagation(); toggleTypeFilter(this.closest('[data-name]').dataset.name)" 
                title="${isShown ? 'Показывается в ленте (клик для скрытия)' : 'Скрыто из ленты (клик для показа)'}">${isShown ? '[✓]' : '[ ]'}</span>
          <span class="cb-stats-icon ${isCounted ? 'active' : 'unchecked'}" 
                onclick="event.stopPropagation(); toggleTypeStatsFilter(this.closest('[data-name]').dataset.name)" 
                title="${isCounted ? 'Учитывается в статистике (клик для исключения)' : 'Исключено из статистики (клик для учёта)'}">${isCounted ? '[#]' : '[ ]'}</span>
        </span>
        <span class="type-name" style="flex:1; min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; padding-left:2px;" 
              title="${escapeHtml(t)} (клик для переключения показа и учёта)">${escapeHtml(t)}</span>
        <span class="type-count-badge">${count}</span>
        ${t !== "(без типа)" ? `<button type="button" class="btn-icon-subtle" title="Удалить тип «${escapeHtml(t)}» из списков" onclick="event.stopPropagation(); deleteType(this.closest('[data-name]').dataset.name)">✕</button>` : ''}
      </div>
    `;
  }
  container.innerHTML = html;
}

function renderStatusesFilter() {
  const container = document.getElementById("statusesFilterList");
  if (!container) return;

  const allStatuses = getAllAvailableStatuses();
  if (allStatuses.length === 0) {
    container.innerHTML = '<div style="color: var(--text-dim); font-size: 0.76rem; padding: 4px;">Статусы не заданы</div>';
    return;
  }

  const noneShown = state.selectedStatuses !== null && state.selectedStatuses.size === 0;
  const anyShown = !noneShown;

  const noneCounted = state.selectedStatsStatuses !== null && state.selectedStatsStatuses.size === 0;
  const anyCounted = !noneCounted;

  let html = `
    <div class="filter-row-col-headers">
      <span class="cb-icons-group">
        <span class="cb-icon header-cb ${anyShown ? '' : 'unchecked'}" 
              onclick="toggleAllStatusesShowHeader()" 
              title="${anyShown ? 'Снять показ со всех статусов' : 'Включить показ всех статусов'}">${anyShown ? '[✓]' : '[ ]'}</span>
        <span class="cb-stats-icon header-cb ${anyCounted ? 'active' : 'unchecked'}" 
              onclick="toggleAllStatusesStatsHeader()" 
              title="${anyCounted ? 'Исключить все статусы из учёта в статистике' : 'Включить учёт всех статусов в статистике'}">${anyCounted ? '[#]' : '[ ]'}</span>
      </span>
      <span style="flex:1; padding-left: 2px;">Статус</span>
    </div>
  `;
  for (const st of allStatuses) {
    const isShown = isStatusSelected(st);
    const isCounted = isStatusCounted(st);
    const customColor = sanitizeHexColor((state.statusColors && state.statusColors[st]) || '');
    let count = 0;
    if (st === "(без статуса)") {
      count = state.sessions.filter(s => !s.status || s.status.trim() === "").length;
    } else {
      count = state.sessions.filter(s => s.status && s.status.toLowerCase() === st.toLowerCase()).length;
    }

    const dotHtml = customColor ? `<span style="width:7px; height:7px; border-radius:50%; background:${customColor}; display:inline-block; margin-right:4px; flex-shrink:0;"></span>` : '';

    html += `
      <div class="type-filter-row ${isShown ? '' : 'dimmed'}" data-name="${escapeHtml(st)}" onclick="toggleStatusRow(this.dataset.name)">
        <span class="cb-icons-group">
          <span class="cb-icon ${isShown ? '' : 'unchecked'}" 
                onclick="event.stopPropagation(); toggleStatusFilter(this.closest('[data-name]').dataset.name)" 
                title="${isShown ? 'Показывается в ленте (клик для скрытия)' : 'Скрыто из ленты (клик для показа)'}">${isShown ? '[✓]' : '[ ]'}</span>
          <span class="cb-stats-icon ${isCounted ? 'active' : 'unchecked'}" 
                onclick="event.stopPropagation(); toggleStatusStatsFilter(this.closest('[data-name]').dataset.name)" 
                title="${isCounted ? 'Учитывается в статистике (клик для исключения)' : 'Исключено из статистики (клик для учёта)'}">${isCounted ? '[#]' : '[ ]'}</span>
        </span>
        ${dotHtml}
        <span class="type-name" style="flex:1; min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; padding-left:2px;" 
              title="${escapeHtml(st)} (клик для переключения показа и учёта)">${escapeHtml(st)}</span>
        <span class="type-count-badge">${count}</span>
      </div>
    `;
  }
  container.innerHTML = html;
}

function renderFiltersSidebar() {
  renderTypesFilter();
  renderStatusesFilter();

  // Update cash pills in sidebar
  document.querySelectorAll("#cashFilterPills .filter-pill").forEach(btn => {
    const val = btn.getAttribute("data-cash");
    btn.classList.toggle("active", (state.filterCash || "all") === val);
  });

  // Update series pills in sidebar
  document.querySelectorAll("#seriesFilterPills .filter-pill").forEach(btn => {
    const val = btn.getAttribute("data-series");
    btn.classList.toggle("active", (state.filterSeries || "all") === val);
  });

  // Update reset button in sidebar
  const btnReset = document.getElementById("btnResetSidebarFilters");
  if (btnReset) {
    btnReset.style.display = getActiveFiltersCount() > 0 ? "inline-block" : "none";
  }

  // Update filter count badge on header button
  const badge = document.getElementById("filterCountBadge");
  const count = getActiveFiltersCount();
  if (badge) {
    badge.textContent = count;
    badge.style.display = count > 0 ? "inline-block" : "none";
  }
}

function getActiveFiltersCount() {
  let count = 0;
  if (state.selectedTypes !== null) count++;
  if (state.selectedStatsTypes !== null) count++;
  if (state.selectedStatuses !== null) count++;
  if (state.selectedStatsStatuses !== null) count++;
  if (state.onlyUncounted) count++;
  if (state.filterCash !== "all" || state.filterMinCash !== null || state.filterMaxCash !== null) count++;
  if (state.filterSeries !== "all") count++;
  if (state.filterMinDur !== null || state.filterMaxDur !== null) count++;
  if (state.filterTimeFrom || state.filterTimeTo) count++;
  if (state.searchQuery && state.searchQuery.trim() !== "") count++;
  return count;
}

function renderActiveFiltersBar() {
  const bar = document.getElementById("activeFiltersBar");
  const list = document.getElementById("activeFiltersList");
  if (!bar || !list) return;

  const count = getActiveFiltersCount();
  if (count === 0) {
    bar.style.display = "none";
    list.innerHTML = "";
    return;
  }

  bar.style.display = "flex";
  let pills = "";

  // Only uncounted pill
  if (state.onlyUncounted) {
    pills += `
      <span class="active-filter-pill" style="border-color: var(--accent-orange); color: var(--accent-orange);">
        <span>⚠️ Только неучтённые в статистике</span>
        <span class="remove-pill" onclick="toggleOnlyUncountedFilter()" title="Снять фильтр">✕</span>
      </span>
    `;
  }

  // Types pills
  if (state.selectedTypes !== null) {
    if (state.selectedTypes.size === 0) {
      pills += `
        <span class="active-filter-pill">
          <span>🏷️ Показ типов: все выключены</span>
          <span class="remove-pill" onclick="toggleAllTypes(true)" title="Включить все типы">✕</span>
        </span>
      `;
    } else {
      state.selectedTypes.forEach(t => {
        pills += `
          <span class="active-filter-pill">
            <span>🏷️ Показ: ${escapeHtml(t)}</span>
            <span class="remove-pill" data-name="${escapeHtml(t)}" onclick="removeTypeFilter(this.dataset.name)" title="Удалить фильтр">✕</span>
          </span>
        `;
      });
    }
  }

  // Stats Types pill
  if (state.selectedStatsTypes !== null) {
    pills += `
      <span class="active-filter-pill" style="border-color: rgba(56, 189, 248, 0.4);">
        <span>📊 Учёт типов: ${state.selectedStatsTypes.size} выбр.</span>
        <span class="remove-pill" onclick="toggleAllTypesStats(true)" title="Включить учёт всех типов">✕</span>
      </span>
    `;
  }

  // Statuses pills
  if (state.selectedStatuses !== null) {
    if (state.selectedStatuses.size === 0) {
      pills += `
        <span class="active-filter-pill">
          <span>📌 Показ статусов: все выключены</span>
          <span class="remove-pill" onclick="toggleAllStatuses(true)" title="Включить все статусы">✕</span>
        </span>
      `;
    } else {
      state.selectedStatuses.forEach(st => {
        pills += `
          <span class="active-filter-pill">
            <span>📌 Показ: ${escapeHtml(st)}</span>
            <span class="remove-pill" data-name="${escapeHtml(st)}" onclick="removeStatusFilter(this.dataset.name)" title="Удалить фильтр">✕</span>
          </span>
        `;
      });
    }
  }

  // Stats Statuses pill
  if (state.selectedStatsStatuses !== null) {
    pills += `
      <span class="active-filter-pill" style="border-color: rgba(56, 189, 248, 0.4);">
        <span>📊 Учёт статусов: ${state.selectedStatsStatuses.size} выбр.</span>
        <span class="remove-pill" onclick="toggleAllStatusesStats(true)" title="Включить учёт всех статусов">✕</span>
      </span>
    `;
  }

  // Cash pill
  if (state.filterCash === "has_cash") {
    pills += `
      <span class="active-filter-pill">
        <span>💰 С кэшем (≠ 0)</span>
        <span class="remove-pill" onclick="setCashFilter('all')" title="Удалить фильтр">✕</span>
      </span>
    `;
  } else if (state.filterCash === "positive") {
    pills += `
      <span class="active-filter-pill">
        <span>💰 Кэш &gt; 0</span>
        <span class="remove-pill" onclick="setCashFilter('all')" title="Удалить фильтр">✕</span>
      </span>
    `;
  } else if (state.filterCash === "negative") {
    pills += `
      <span class="active-filter-pill">
        <span>💰 Кэш &lt; 0</span>
        <span class="remove-pill" onclick="setCashFilter('all')" title="Удалить фильтр">✕</span>
      </span>
    `;
  } else if (state.filterCash === "no_cash") {
    pills += `
      <span class="active-filter-pill">
        <span>💰 Без кэша (= 0)</span>
        <span class="remove-pill" onclick="setCashFilter('all')" title="Удалить фильтр">✕</span>
      </span>
    `;
  }
  if (state.filterMinCash !== null || state.filterMaxCash !== null) {
    const minTxt = state.filterMinCash !== null ? `от ${state.filterMinCash}` : '';
    const maxTxt = state.filterMaxCash !== null ? `до ${state.filterMaxCash}` : '';
    pills += `
      <span class="active-filter-pill">
        <span>💰 Кэш: ${minTxt} ${maxTxt}</span>
        <span class="remove-pill" onclick="clearCashRangeFilter()" title="Удалить фильтр">✕</span>
      </span>
    `;
  }

  // Series pill
  if (state.filterSeries === "series_only") {
    pills += `
      <span class="active-filter-pill">
        <span>🔁 Только серии</span>
        <span class="remove-pill" onclick="setSeriesFilter('all')" title="Удалить фильтр">✕</span>
      </span>
    `;
  } else if (state.filterSeries === "single_only") {
    pills += `
      <span class="active-filter-pill">
        <span>🔁 Только одиночные</span>
        <span class="remove-pill" onclick="setSeriesFilter('all')" title="Удалить фильтр">✕</span>
      </span>
    `;
  }

  // Duration pill
  if (state.filterMinDur !== null || state.filterMaxDur !== null) {
    const minTxt = state.filterMinDur !== null ? `от ${state.filterMinDur}м` : '';
    const maxTxt = state.filterMaxDur !== null ? `до ${state.filterMaxDur}м` : '';
    pills += `
      <span class="active-filter-pill">
        <span>⏱️ Длительность: ${minTxt} ${maxTxt}</span>
        <span class="remove-pill" onclick="clearDurationFilter()" title="Удалить фильтр">✕</span>
      </span>
    `;
  }

  // Time pill
  if (state.filterTimeFrom || state.filterTimeTo) {
    const fromTxt = state.filterTimeFrom ? `с ${state.filterTimeFrom}` : '';
    const toTxt = state.filterTimeTo ? `по ${state.filterTimeTo}` : '';
    pills += `
      <span class="active-filter-pill">
        <span>🕒 Время: ${fromTxt} ${toTxt}</span>
        <span class="remove-pill" onclick="clearTimeRangeFilter()" title="Удалить фильтр">✕</span>
      </span>
    `;
  }

  // Search query pill
  if (state.searchQuery && state.searchQuery.trim() !== "") {
    pills += `
      <span class="active-filter-pill">
        <span>🔍 «${escapeHtml(state.searchQuery)}»</span>
        <span class="remove-pill" onclick="clearSearchFilter()" title="Очистить поиск">✕</span>
      </span>
    `;
  }

  list.innerHTML = pills;
}

function updateTypeDatalist() {
  const datalist = document.getElementById("typesDatalist");
  if (!datalist) return;
  datalist.innerHTML = state.types.map(t => `<option value="${escapeHtml(t)}">`).join("");
}

// ==================== IN-APP PROMPT / MULTI-LINE MODAL ====================

let inAppInputCallback = null;
let inAppInputIsMultiLine = false;

function openInAppInputModal({ title, label, hint, initialValue, isMultiLine, placeholder, onConfirm }) {
  const modal = document.getElementById("modalInAppInput");
  if (!modal) return;

  inAppInputIsMultiLine = !!isMultiLine;
  document.getElementById("inAppInputTitle").textContent = title || "Ввод данных";
  document.getElementById("inAppInputLabel").textContent = label || "Введите значения:";
  document.getElementById("inAppInputHint").textContent = hint || (isMultiLine
    ? "Каждый пункт с новой строки. [Ctrl+Enter] или [OK] — сохранить, [Esc] — отмена."
    : "[Enter] или [OK] — сохранить, [Esc] — отмена.");

  const textarea = document.getElementById("inAppInputText");
  textarea.value = initialValue || "";
  textarea.placeholder = placeholder || "";
  textarea.rows = isMultiLine ? 5 : 2;

  inAppInputCallback = onConfirm;

  openModal("modalInAppInput");

  setTimeout(() => {
    textarea.focus();
    if (textarea.value) {
      textarea.select();
    }
  }, 50);
}

function submitInAppInputModal() {
  const textarea = document.getElementById("inAppInputText");
  const val = textarea.value;
  const cb = inAppInputCallback;
  closeInAppInputModal();
  if (typeof cb === "function") {
    cb(val);
  }
}

function closeInAppInputModal() {
  closeModal("modalInAppInput");
  inAppInputCallback = null;
  inAppInputIsMultiLine = false;
}

function onInAppInputKeyDown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
    e.preventDefault();
    submitInAppInputModal();
  } else if (e.key === "Enter" && !inAppInputIsMultiLine) {
    e.preventDefault();
    submitInAppInputModal();
  } else if (e.key === "Escape") {
    e.preventDefault();
    closeInAppInputModal();
  }
}

// ----------------- TIME INPUT & WHEEL PICKER -----------------

function parseTimeString(input) {
  if (!input) return null;
  let s = String(input).trim();
  if (!s) return null;
  // Replace delimiters (. , - space) with ':'
  s = s.replace(/[.\-\s,]+/g, ':');
  let hh = 0, mm = 0;
  if (s.includes(':')) {
    const parts = s.split(':').filter(p => p !== '');
    if (parts.length >= 2) {
      hh = parseInt(parts[0], 10);
      mm = parseInt(parts[1], 10);
    } else if (parts.length === 1) {
      hh = parseInt(parts[0], 10);
      mm = 0;
    } else {
      return null;
    }
  } else {
    switch (s.length) {
      case 1:
      case 2:
        hh = parseInt(s, 10);
        mm = 0;
        break;
      case 3:
        hh = parseInt(s.slice(0, 1), 10);
        mm = parseInt(s.slice(1), 10);
        break;
      case 4:
        hh = parseInt(s.slice(0, 2), 10);
        mm = parseInt(s.slice(2), 10);
        break;
      default:
        return null;
    }
  }
  if (isNaN(hh) || isNaN(mm)) return null;
  if (hh === 24 && mm === 0) hh = 0;
  if (hh < 0 || hh > 23 || mm < 0 || mm > 59) return null;
  const pad = (n) => String(n).padStart(2, '0');
  return `${pad(hh)}:${pad(mm)}`;
}

function normalizeFormTimeInput(el) {
  if (!el || !el.value) return;
  const parsed = parseTimeString(el.value);
  if (parsed) {
    el.value = parsed;
    el.classList.remove('input-error');
  }
}

function updateTimeSelect(selectedVal) {
  const inp = document.getElementById("formTime");
  if (!inp) return;
  const curVal = selectedVal !== undefined ? selectedVal : (inp.value || "10:00");
  const parsed = parseTimeString(curVal);
  inp.value = parsed || "10:00";
}

let wheelState = {
  hours: 10,
  minutes: 0,
  initialized: false,
};

function initTimeWheelScrollers() {
  if (wheelState.initialized) return;
  const hScroller = document.getElementById("wheelHoursScroller");
  const mScroller = document.getElementById("wheelMinutesScroller");
  if (!hScroller || !mScroller) return;

  // Build 24 hours (00 to 23)
  let hHtml = '<div class="time-wheel-spacer"></div>';
  for (let i = 0; i < 24; i++) {
    const val = String(i).padStart(2, '0');
    hHtml += `<div class="time-wheel-item" data-val="${i}" onclick="selectWheelItem('hours', ${i})">${val}</div>`;
  }
  hHtml += '<div class="time-wheel-spacer"></div>';
  hScroller.innerHTML = hHtml;

  // Build 60 minutes (00 to 59)
  let mHtml = '<div class="time-wheel-spacer"></div>';
  for (let i = 0; i < 60; i++) {
    const val = String(i).padStart(2, '0');
    mHtml += `<div class="time-wheel-item" data-val="${i}" onclick="selectWheelItem('minutes', ${i})">${val}</div>`;
  }
  mHtml += '<div class="time-wheel-spacer"></div>';
  mScroller.innerHTML = mHtml;

  wheelState.initialized = true;
}

function openTimeWheelPickerModal() {
  initTimeWheelScrollers();
  const timeInp = document.getElementById("formTime");
  const cur = timeInp ? parseTimeString(timeInp.value) || "10:00" : "10:00";
  const [hStr, mStr] = cur.split(":");
  wheelState.hours = parseInt(hStr, 10) || 0;
  wheelState.minutes = parseInt(mStr, 10) || 0;

  openModal("modalTimeWheelPicker");

  // Sync scroll positions after modal displays
  setTimeout(() => {
    scrollWheelToValue('hours', wheelState.hours, false);
    scrollWheelToValue('minutes', wheelState.minutes, false);
    updateWheelDisplay();
  }, 40);
}

function scrollWheelToValue(type, val, smooth = true) {
  const scroller = document.getElementById(type === 'hours' ? 'wheelHoursScroller' : 'wheelMinutesScroller');
  if (!scroller) return;
  const itemHeight = 40;
  const targetTop = val * itemHeight;
  scroller.scrollTo({
    top: targetTop,
    behavior: smooth ? 'smooth' : 'auto'
  });
  updateWheelSelectedClass(type, val);
}

function selectWheelItem(type, val) {
  if (type === 'hours') wheelState.hours = val;
  else wheelState.minutes = val;
  scrollWheelToValue(type, val, true);
  updateWheelDisplay();
}

function stepWheel(type, delta) {
  if (type === 'hours') {
    let next = (wheelState.hours + delta) % 24;
    if (next < 0) next += 24;
    wheelState.hours = next;
    scrollWheelToValue('hours', wheelState.hours, true);
  } else {
    let next = (wheelState.minutes + delta) % 60;
    if (next < 0) next += 60;
    wheelState.minutes = next;
    scrollWheelToValue('minutes', wheelState.minutes, true);
  }
  updateWheelDisplay();
}

let wheelScrollDebounce = null;
function onWheelScroll(type) {
  if (wheelScrollDebounce) clearTimeout(wheelScrollDebounce);
  wheelScrollDebounce = setTimeout(() => {
    const scroller = document.getElementById(type === 'hours' ? 'wheelHoursScroller' : 'wheelMinutesScroller');
    if (!scroller) return;
    const itemHeight = 40;
    const maxVal = type === 'hours' ? 23 : 59;
    let idx = Math.round(scroller.scrollTop / itemHeight);
    if (idx < 0) idx = 0;
    if (idx > maxVal) idx = maxVal;
    if (type === 'hours') wheelState.hours = idx;
    else wheelState.minutes = idx;
    updateWheelSelectedClass(type, idx);
    updateWheelDisplay();
  }, 60);
}

function updateWheelSelectedClass(type, val) {
  const scroller = document.getElementById(type === 'hours' ? 'wheelHoursScroller' : 'wheelMinutesScroller');
  if (!scroller) return;
  const items = scroller.querySelectorAll('.time-wheel-item');
  items.forEach(it => {
    const itVal = parseInt(it.dataset.val, 10);
    it.classList.toggle('selected', itVal === val);
  });
}

function updateWheelDisplay() {
  const hEl = document.getElementById("twDisplayHours");
  const mEl = document.getElementById("twDisplayMinutes");
  if (hEl) hEl.textContent = String(wheelState.hours).padStart(2, '0');
  if (mEl) mEl.textContent = String(wheelState.minutes).padStart(2, '0');
}

function setWheelTimePreset(preset) {
  if (preset === 'now') {
    const now = new Date();
    wheelState.hours = now.getHours();
    wheelState.minutes = now.getMinutes();
  } else {
    const parts = preset.split(':');
    wheelState.hours = parseInt(parts[0], 10) || 0;
    wheelState.minutes = parseInt(parts[1], 10) || 0;
  }
  scrollWheelToValue('hours', wheelState.hours, true);
  scrollWheelToValue('minutes', wheelState.minutes, true);
  updateWheelDisplay();
}

function confirmTimeWheelPicker() {
  const hStr = String(wheelState.hours).padStart(2, '0');
  const mStr = String(wheelState.minutes).padStart(2, '0');
  const inp = document.getElementById("formTime");
  if (inp) {
    inp.value = `${hStr}:${mStr}`;
    inp.classList.remove('input-error');
  }
  closeModal('modalTimeWheelPicker');
}

function updateTypeSelect(selectedVal) {
  const sel = document.getElementById("formType");
  if (!sel) return;
  const types = state.types || [];
  const curVal = selectedVal !== undefined ? selectedVal : sel.value;
  let optionsHtml = types.map(t => `<option value="${escapeHtml(t)}">${escapeHtml(t)}</option>`).join("");
  if (curVal && !types.includes(curVal) && curVal !== "__custom__") {
    optionsHtml = `<option value="${escapeHtml(curVal)}">${escapeHtml(curVal)}</option>` + optionsHtml;
  }
  optionsHtml += `<option value="__custom__">✏️ + Свой тип...</option>`;
  sel.innerHTML = optionsHtml;
  if (curVal && curVal !== "__custom__") {
    sel.value = curVal;
  } else if (types.length > 0) {
    sel.value = types[0];
  }
}

function promptCustomType() {
  openInAppInputModal({
    title: "Добавить типы записей",
    label: "Введите типы записей (можно несколько, через Enter или точку с запятой):",
    hint: "Каждый пункт с новой строки. [Ctrl+Enter] или [OK] — сохранить, [Esc] — отмена.",
    placeholder: "Стрельба из лука\nМетание ножей\nПлавание",
    isMultiLine: true,
    initialValue: "",
    onConfirm: async (text) => {
      const lines = text.split(/[\n;]/).map(l => l.trim()).filter(Boolean);
      if (lines.length === 0) {
        updateTypeSelect();
        return;
      }
      try {
        const res = await apiFetch("/api/types", {
          method: "POST",
          body: JSON.stringify({ types: lines }),
        });
        if (res && Array.isArray(res.types)) {
          state.types = res.types;
        } else {
          for (const line of lines) {
            if (!state.types.includes(line)) state.types.push(line);
          }
        }
      } catch (err) {
        console.error("Failed to persist types:", err);
        for (const line of lines) {
          if (!state.types.includes(line)) state.types.push(line);
        }
      }
      renderTypesFilter();
      updateTypeDatalist();
      updateTypeSelect(lines[0]);
      renderSettingsManageLists();
    }
  });
}

function updateStatusSelect(selectedVal) {
  const sel = document.getElementById("formStatus");
  if (!sel) return;
  const statuses = (state.statuses && state.statuses.length > 0)
    ? state.statuses
    : ["Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"];
  const curVal = selectedVal !== undefined ? selectedVal : sel.value;
  let optionsHtml = statuses.map(st => `<option value="${escapeHtml(st)}">${escapeHtml(st)}</option>`).join("");
  optionsHtml += `<option value="">~пусто~</option>`;
  if (curVal && !statuses.includes(curVal) && curVal !== "__custom__" && curVal !== "~пусто~") {
    optionsHtml = `<option value="${escapeHtml(curVal)}">${escapeHtml(curVal)}</option>` + optionsHtml;
  }
  optionsHtml += `<option value="__custom__">✏️ + Свой статус...</option>`;
  sel.innerHTML = optionsHtml;
  if (curVal === "" || curVal === "~пусто~") {
    sel.value = "";
  } else if (curVal && curVal !== "__custom__") {
    sel.value = curVal;
  } else if (statuses.length > 0) {
    sel.value = statuses[0];
  }
}

let pendingStatusCreationContext = null; // "form" or "popup"
let pendingStatusCreationTarget = null;  // { isBatch: boolean, targetId: string|null }

function openCreateStatusModal(context) {
  pendingStatusCreationContext = context || "popup";
  if (pendingStatusCreationContext !== "popup") {
    pendingStatusCreationTarget = null;
  }
  const nameInp = document.getElementById("createStatusNameInput");
  if (nameInp) nameInp.value = "";
  selectCreateStatusColor("#06b6d4");
  openModal("modalCreateStatus");
  setTimeout(() => {
    if (nameInp) nameInp.focus();
  }, 60);
}

function selectCreateStatusColor(color) {
  const hiddenInp = document.getElementById("createStatusSelectedColor");
  if (hiddenInp) hiddenInp.value = color;
  document.querySelectorAll("#createStatusColorSwatches .color-swatch-btn").forEach(btn => {
    if (btn.tagName.toLowerCase() === "label") {
      btn.classList.toggle("active", !btn.getAttribute("data-color") && color && !["#06b6d4", "#22c55e", "#eab308", "#f97316", "#ef4444", "#a855f7", "#ec4899", "#64748b"].includes(color));
    } else {
      btn.classList.toggle("active", btn.getAttribute("data-color") === color);
    }
  });
}

async function submitCreateStatusModal(e) {
  if (e && typeof e.preventDefault === "function") {
    e.preventDefault();
  }
  const nameInp = document.getElementById("createStatusNameInput");
  const name = nameInp ? nameInp.value.trim() : "";
  if (!name) return;
  const color = document.getElementById("createStatusSelectedColor")?.value || "#06b6d4";

  try {
    const res = await apiFetch("/api/statuses", {
      method: "POST",
      body: JSON.stringify({ name, color }),
    });
    if (res && Array.isArray(res.statuses)) {
      state.statuses = res.statuses;
    } else if (!state.statuses.includes(name)) {
      state.statuses.push(name);
    }
    state.allKnownStatuses.add(name);
    state.statusColors[name] = color;

    closeModal("modalCreateStatus");
    updateStatusSelect(name);
    renderStatusesFilter();
    renderSettingsManageLists();

    if (pendingStatusCreationContext === "popup" && pendingStatusCreationTarget) {
      state.isBatchStatusPicker = pendingStatusCreationTarget.isBatch;
      state.statusPopupTargetId = pendingStatusCreationTarget.targetId;
      pendingStatusCreationTarget = null;
      await selectNewStatus(name);
    }
  } catch (err) {
    showToast("Не удалось создать статус: " + err.message, "error");
  }
}

function promptCustomStatusInForm() {
  openCreateStatusModal("form");
}

function updateNamesDatalist() {
  const datalist = document.getElementById("namesDatalist");
  if (!datalist) return;
  const seen = new Set();
  const names = [];
  if (state.config && Array.isArray(state.config.custom_names)) {
    for (const n of state.config.custom_names) {
      const s = (n || "").trim();
      if (s && !seen.has(s)) {
        seen.add(s);
        names.push(s);
      }
    }
  }
  const sessionLists = [state.sessions, state.allSessions];
  for (const list of sessionLists) {
    if (Array.isArray(list)) {
      for (const sess of list) {
        const s = (sess.name || "").trim();
        if (s && !seen.has(s)) {
          seen.add(s);
          names.push(s);
        }
      }
    }
  }
  datalist.innerHTML = names.map(n => `<option value="${escapeHtml(n)}">`).join("");
}

function renderMiniCalendar() {
  const title = document.getElementById("calMonthTitle");
  const grid = document.getElementById("calGrid");
  if (!title || !grid) return;

  const monthNames = [
    "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
    "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"
  ];
  title.textContent = `${monthNames[state.calMonth]} ${state.calYear}`;

  grid.className = "cal-grid cal-grid-with-weeks";

  const dayHeaders = ["№", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];
  let html = dayHeaders.map(d => `<span class="cal-day-header">${d}</span>`).join("");

  const firstDayOfMonth = new Date(state.calYear, state.calMonth, 1);
  const startDayOfWeek = (firstDayOfMonth.getDay() + 6) % 7; // 0 = Mon, 6 = Sun

  const startMonday = new Date(firstDayOfMonth);
  startMonday.setDate(firstDayOfMonth.getDate() - startDayOfWeek);

  const today = getEffectiveDate();
  const todayISO = toISODate(today);

  // Set of dates having events (check from loaded sessions and year cache)
  const eventDaysSet = new Set();
  for (const s of state.sessions) {
    const d = sessionDate(s);
    if (d) eventDaysSet.add(d);
  }
  if (state.yearViewSessions) {
    for (const s of state.yearViewSessions) {
      const d = sessionDate(s);
      if (d) eventDaysSet.add(d);
    }
  }

  // Render week by week (up to 6 rows)
  for (let w = 0; w < 6; w++) {
    const rowMon = new Date(startMonday);
    rowMon.setDate(startMonday.getDate() + w * 7);

    // Stop if past the month and not the first week
    if (w > 0 && rowMon.getMonth() !== state.calMonth && rowMon > firstDayOfMonth) {
      break;
    }

    const rowSun = new Date(rowMon);
    rowSun.setDate(rowMon.getDate() + 6);

    const rowMonISO = toISODate(rowMon);
    const rowSunISO = toISODate(rowSun);

    const rowThu = new Date(rowMon);
    rowThu.setDate(rowMon.getDate() + 3);
    const weekNum = getISOWeekNumber(rowThu);

    const isRowActive = (state.rangeStart === rowMonISO && state.rangeEnd === rowSunISO);

    // Week button
    html += `<button type="button" class="cal-week-btn ${isRowActive ? 'active' : ''}" onclick="selectCalendarWeek('${rowMonISO}', '${rowSunISO}')" title="Выбрать неделю ${weekNum}">Н${weekNum}</button>`;

    // 7 days of this row
    for (let d = 0; d < 7; d++) {
      const cellDate = new Date(rowMon);
      cellDate.setDate(rowMon.getDate() + d);
      const cellISO = toISODate(cellDate);
      const isOtherMonth = cellDate.getMonth() !== state.calMonth;
      const dayNum = cellDate.getDate();

      const isToday = (cellISO === todayISO);
      const hasEvents = eventDaysSet.has(cellISO);

      let isSelected = false;
      let isInRange = false;
      let isStart = false;
      let isEnd = false;

      // NO highlight if "all" period is chosen!
      if (state.currentPeriod !== "all") {
        if (state.currentPeriod === "today" || state.currentPeriod === "day") {
          if (state.selectedDate === cellISO) {
            isSelected = true;
          }
        } else if (state.rangeStart && state.rangeEnd) {
          if (cellISO >= state.rangeStart && cellISO <= state.rangeEnd) {
            isInRange = true;
            if (cellISO === state.rangeStart) isStart = true;
            if (cellISO === state.rangeEnd) isEnd = true;
          }
        }
      }

      const classes = ["cal-day-cell"];
      if (isOtherMonth) classes.push("other-month");
      if (isToday) classes.push("today");
      if (isSelected) classes.push("selected");
      if (isInRange) classes.push("range-selected");
      if (isStart) classes.push("range-start");
      if (isEnd) classes.push("range-end");
      if (hasEvents) classes.push("has-events");

      html += `<button type="button" class="${classes.join(' ')}" onclick="selectCalendarDate('${cellISO}')" title="${formatISODate(cellISO)}${hasEvents ? ' (есть записи)' : ''}">${dayNum}</button>`;
    }
  }

  grid.innerHTML = html;
}

function renderStats(data) {
  const showDur = isFieldVisible("duration");
  const showCash = isFieldVisible("cash");
  const showType = isFieldVisible("type");

  const totalHoursEl = document.getElementById("statsTotalHours")?.closest(".stat-col") || document.getElementById("statsTotalHours")?.parentElement;
  if (totalHoursEl) totalHoursEl.style.display = showDur ? "" : "none";

  const totalCashElWrap = document.getElementById("statsTotalCash")?.closest(".stat-col") || document.getElementById("statsTotalCash")?.parentElement;
  if (totalCashElWrap) totalCashElWrap.style.display = showCash ? "" : "none";

  const avgDurEl = document.getElementById("statsAvgDur");
  if (avgDurEl) avgDurEl.style.display = showDur ? "" : "none";

  const heroEl = document.querySelector(".stats-hero-3");
  if (heroEl) {
    let visibleCols = 1;
    if (showDur) visibleCols++;
    if (showCash) visibleCols++;
    heroEl.style.gridTemplateColumns = `repeat(${visibleCols}, minmax(0, 1fr))`;
  }

  const breakdownTitle = document.querySelector(".stats-breakdown-title");
  const barsContainer = document.getElementById("statsBars");
  if (breakdownTitle) breakdownTitle.style.display = (showDur && showType) ? "" : "none";
  if (barsContainer) barsContainer.style.display = (showDur && showType) ? "" : "none";

  document.getElementById("statsTotalHours").textContent = `${data.total_hours.toFixed(1)} ч`;
  document.getElementById("statsTotalMin").textContent = `${data.total_minutes} минут`;
  document.getElementById("statsTotalCount").textContent = data.count;

  const avg = data.count > 0 ? (data.total_minutes / data.count).toFixed(1) : 0;
  document.getElementById("statsAvgDur").textContent = `средн. ${avg} мин`;

  const totalCashEl = document.getElementById("statsTotalCash");
  if (totalCashEl) {
    const totalCash = data.total_cash !== undefined ? data.total_cash : 0;
    totalCashEl.textContent = formatCash(totalCash);
    totalCashEl.classList.remove("stat-yellow", "stat-green", "stat-red");
    if (totalCash > 0) {
      totalCashEl.classList.add("stat-green");
    } else if (totalCash < 0) {
      totalCashEl.classList.add("stat-red");
    } else {
      totalCashEl.classList.add("stat-yellow");
    }
  }

  // Update Period Badge in Stats Header
  const periodBadge = document.getElementById("statsPeriodBadge");
  if (periodBadge) {
    let pLabel = "Все";
    if (state.currentPeriod === "month") pLabel = "Месяц";
    else if (state.currentPeriod === "week") pLabel = "Неделя";
    else if (state.currentPeriod === "today") pLabel = "Сегодня";
    else if (state.currentPeriod === "range") pLabel = "Период";
    else if (state.currentPeriod === "day") pLabel = "День";
    periodBadge.textContent = pLabel;
  }

  // Uncounted in stats box & link
  const uncountedBox = document.getElementById("statsUncountedBox");
  const uncountedCountEl = document.getElementById("statsUncountedCount");
  const excludedCount = data.excluded_count !== undefined ? data.excluded_count : 0;
  if (uncountedBox && uncountedCountEl) {
    uncountedCountEl.textContent = excludedCount;
    if (excludedCount > 0 || state.onlyUncounted) {
      uncountedBox.style.display = "block";
      if (state.onlyUncounted) {
        uncountedBox.style.background = "rgba(251, 146, 60, 0.2)";
        uncountedBox.style.borderColor = "var(--accent-orange)";
      } else {
        uncountedBox.style.background = "rgba(251, 146, 60, 0.08)";
        uncountedBox.style.borderColor = "rgba(251, 146, 60, 0.35)";
      }
    } else {
      uncountedBox.style.display = "none";
    }
  }

  // Breakdown by type
  if (showDur && showType) {
    const byType = {};
    for (const s of state.sessions) {
      const t = s.type || "(без типа)";
      byType[t] = (byType[t] || 0) + (s.duration || 0);
    }

    const sortedTypes = Object.entries(byType).sort((a, b) => b[1] - a[1]);

    if (sortedTypes.length === 0) {
      barsContainer.innerHTML = '<div style="color: var(--text-dim); font-size: 0.74rem;">Нет данных</div>';
      return;
    }

    const colors = [
      "var(--accent-blue)", "var(--accent-orange)", "var(--accent-green)",
      "var(--accent-cyan)", "var(--accent-magenta)", "var(--accent-yellow)"
    ];

    let barsHtml = "";
    sortedTypes.forEach(([type, mins], idx) => {
      const pct = data.total_minutes > 0 ? Math.round((mins / data.total_minutes) * 100) : 0;
      const hrs = (mins / 60).toFixed(1);
      const color = colors[idx % colors.length];

      barsHtml += `
        <div class="bar-row">
          <div class="bar-labels">
            <span class="bar-type-name">${escapeHtml(type)}</span>
            <span class="bar-type-val">${hrs} ч (${pct}%)</span>
          </div>
          <div class="bar-track">
            <div class="bar-fill" style="width: ${pct}%; background: ${color};"></div>
          </div>
        </div>
      `;
    });

    barsContainer.innerHTML = barsHtml;
  }
}

function renderInspector(s) {
  const box = document.getElementById("inspectorContent");
  if (!s) {
    clearInspector();
    return;
  }

  const statusClass = getStatusClass(s.status);
  const statusLabel = s.status ? s.status : "~пусто~";
  const repeatText = s.series_id ? `Серия: ${s.series_id}` : "Одиночная запись";

  const showDate = isFieldVisible("date");
  const showTime = isFieldVisible("time");
  const showName = isFieldVisible("name");
  const showType = isFieldVisible("type");
  const showDur = isFieldVisible("duration");
  const showCash = isFieldVisible("cash");
  const showStatus = isFieldVisible("status");
  const showNotes = isFieldVisible("notes");

  let html = `
    <div class="detail-field">
      <span class="detail-label">ИД:</span>
      <span class="detail-val" style="font-family: var(--font-mono); color: var(--accent-yellow);">${s.id}</span>
    </div>
  `;

  if (showDate) {
    html += `
    <div class="detail-field">
      <span class="detail-label">Дата:</span>
      <span class="detail-val detail-val-editable" onclick="editFocusedField('date')" title="Нажмите для правки">
        📅 ${formatISODate(sessionDate(s))}
      </span>
    </div>
    `;
  }

  if (showTime) {
    html += `
    <div class="detail-field">
      <span class="detail-label">Время:</span>
      <span class="detail-val detail-val-editable" onclick="editFocusedField('time')" title="Нажмите для правки">
        🕒 ${s.time || '--:--'}
      </span>
    </div>
    `;
  }

  if (showName) {
    html += `
    <div class="detail-field">
      <span class="detail-label">Название:</span>
      <span class="detail-val detail-val-editable" style="color: var(--accent-green); font-weight: 700;" onclick="editFocusedField('name')" title="Нажмите для правки">
        ${escapeHtml(s.name)}
      </span>
    </div>
    `;
  }

  if (showType) {
    html += `
    <div class="detail-field">
      <span class="detail-label">Тип:</span>
      <span class="detail-val detail-val-editable" onclick="editFocusedField('type')" title="Нажмите для правки">
        🏷️ ${escapeHtml(s.type || '(без типа)')}
      </span>
    </div>
    `;
  }

  if (showDur) {
    html += `
    <div class="detail-field">
      <span class="detail-label">Длительность:</span>
      <span class="detail-val detail-val-editable" style="color: var(--accent-orange);" onclick="editFocusedField('duration')" title="Нажмите для правки">
        ⏱️ ${s.duration} мин (${(s.duration / 60).toFixed(1)} ч)
      </span>
    </div>
    `;
  }

  if (showCash) {
    html += `
    <div class="detail-field">
      <span class="detail-label">Кэш:</span>
      <span class="detail-val detail-val-editable" style="color: var(--accent-yellow); font-family: var(--font-mono);" onclick="editFocusedField('cash')" title="Нажмите для правки">
        ${formatCash(s.cash)}
      </span>
    </div>
    `;
  }

  if (showStatus) {
    const customStatusColor = sanitizeHexColor((s.status && state.statusColors && state.statusColors[s.status]) || '');
    const statusStyle = customStatusColor
      ? `style="border-color: ${customStatusColor}; color: ${customStatusColor}; background: ${hexToRgba(customStatusColor, 0.15)};"`
      : '';
    html += `
    <div class="detail-field">
      <span class="detail-label">Статус:</span>
      <span class="detail-val">
        <span class="status-pill ${statusClass}" ${statusStyle} onclick="onStatusPillClick(event, '${s.id}')" title="Нажмите для смены статуса">
          ${escapeHtml(statusLabel)} ▾
        </span>
      </span>
    </div>
    `;
  }

  // Stats accounting toggle
  html += `
    <div class="detail-field">
      <span class="detail-label">В статистике:</span>
      <span class="detail-val detail-val-editable" onclick="toggleSessionNoStats('${s.id}')" title="Нажмите, чтобы переключить учёт в статистике" style="color: ${s.no_stats ? 'var(--accent-orange)' : 'var(--accent-cyan)'}; font-weight: 600;">
        ${s.no_stats ? '⊘ Исключена' : '✓ Учитывается'} ▾
      </span>
    </div>
  `;

  // Color backlight
  const safeInspectorColor = sanitizeHexColor(s.color);
  const colorSwatch = safeInspectorColor
    ? `<span style="display:inline-block; width:12px; height:12px; border-radius:50%; background:${safeInspectorColor}; vertical-align:middle; margin-right:4px; box-shadow: 0 0 4px ${safeInspectorColor};"></span>${escapeHtml(safeInspectorColor)}`
    : 'Без цвета';
  html += `
    <div class="detail-field">
      <span class="detail-label">Цвет записи:</span>
      <span class="detail-val detail-val-editable" onclick="openSessionColorPicker('${s.id}')" title="Нажмите для смены цвета подсветки">
        ${colorSwatch} ▾
      </span>
    </div>
  `;

  html += `
    <div class="detail-field">
      <span class="detail-label">Повтор:</span>
      <span class="detail-val" style="color: var(--accent-magenta);">${repeatText}</span>
    </div>
  `;

  if (showNotes) {
    html += `
    <div class="detail-field" style="flex-direction: column; gap: 4px; margin-top: 6px;">
      <span class="detail-label">Комментарий:</span>
      <div class="detail-notes-box" onclick="editFocusedField('notes')" title="Нажмите для правки заметки">
        ${s.notes ? escapeHtml(s.notes) : '<span style="color: var(--text-dim); font-style: italic;">Нажмите, чтобы добавить заметку...</span>'}
      </div>
    </div>
    `;
  }

  box.innerHTML = html;
}

function clearInspector() {
  document.getElementById("inspectorContent").innerHTML = `
    <div class="empty-hint">Выберите запись в списке для просмотра деталей</div>
  `;
}

async function toggleSessionNoStats(id) {
  const sess = state.sessions.find(s => s.id === id);
  if (!sess) return;
  const newNoStats = !sess.no_stats;
  try {
    await apiFetch(`/api/sessions/${id}/field`, {
      method: "PATCH",
      body: JSON.stringify({ field: "no_stats", value: newNoStats }),
    });
    sess.no_stats = newNoStats;
    renderFeed();
    if (state.focusedId === id) {
      renderInspector(sess);
    }
    refreshData();
  } catch (err) {
    showToast("Не удалось изменить учёт в статистике: " + err.message, "error");
  }
}

function openSessionColorPicker(id) {
  if (!id) return;
  openColorPickerModalForIds([id], false);
}

function ctxToggleStats() {
  const id = state.contextTargetId || state.focusedId;
  hideContextMenu();
  if (id) {
    toggleSessionNoStats(id);
  }
}

function ctxChangeColor() {
  const id = state.contextTargetId || state.focusedId;
  hideContextMenu();
  if (id) {
    openSessionColorPicker(id);
  }
}

// ======================== INTERACTION HANDLERS ========================

function setFocusedSession(id) {
  state.focusedId = id;
  document.querySelectorAll(".session-row").forEach(r => {
    const isTarget = r.dataset.id === id;
    r.classList.toggle("selected", isTarget);
    const cursor = r.querySelector(".row-cursor");
    if (cursor) cursor.textContent = isTarget ? "▶" : "";
  });

  const s = state.sessions.find(x => x.id === id);
  renderInspector(s);
}

function onRowClick(id) {
  setFocusedSession(id);
}

function onRowDblClick(id) {
  setFocusedSession(id);
  editFocusedSession();
}

function positionFloatingPopover(el, anchor, displayMode = "block") {
  if (!el) return;
  el.style.display = displayMode;
  const width = el.offsetWidth || 190;
  const height = el.offsetHeight || 220;
  const margin = 10;

  let rawLeft = margin;
  let rawTop = margin;
  let flipTop = null;

  if (anchor && typeof anchor.left === "number" && typeof anchor.bottom === "number") {
    // DOMRect (viewport coordinates)
    rawLeft = anchor.left + window.scrollX;
    rawTop = anchor.bottom + window.scrollY + 6;
    flipTop = anchor.top + window.scrollY - height - 6;
  } else if (anchor && typeof anchor.x === "number" && typeof anchor.y === "number") {
    // Point (page coordinates)
    rawLeft = anchor.x;
    rawTop = anchor.y;
    flipTop = anchor.y - height;
  }

  const minLeft = window.scrollX + margin;
  const maxLeft = Math.max(minLeft, window.scrollX + window.innerWidth - width - margin);
  const left = Math.max(minLeft, Math.min(rawLeft, maxLeft));

  const minTop = window.scrollY + margin;
  const maxTop = Math.max(minTop, window.scrollY + window.innerHeight - height - margin);
  let top = rawTop;
  if (top > maxTop && flipTop !== null && flipTop >= minTop) {
    top = flipTop;
  }
  top = Math.max(minTop, Math.min(top, maxTop));

  el.style.left = `${left}px`;
  el.style.top = `${top}px`;
}

function onRowContextMenu(e, id) {
  e.preventDefault();
  e.stopPropagation();
  hideStatusPopup();
  setFocusedSession(id);
  state.contextTargetId = id;
  state.lastContextMenuPoint = { x: e.pageX, y: e.pageY };

  const menu = document.getElementById("rowContextMenu");
  positionFloatingPopover(menu, { x: e.pageX, y: e.pageY }, "flex");
}

// ----------------- QUICK STATUS PICKER -----------------

function renderStatusPickerPopup() {
  const popup = document.getElementById("statusPickerPopup");
  if (!popup) return;
  const listEl = popup.querySelector(".status-options-list");
  if (!listEl) return;

  const statuses = (state.statuses && state.statuses.length > 0)
    ? state.statuses
    : ["Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"];

  const getStatusMeta = (st) => {
    switch (st) {
      case "Активно": return { dot: "dot-green", icon: "●" };
      case "Завершено": return { dot: "dot-green", icon: "✓" };
      case "В процессе": return { dot: "dot-yellow", icon: "◐" };
      case "Запланировано": return { dot: "dot-purple", icon: "◷" };
      case "Пропущено": return { dot: "dot-orange", icon: "⊘" };
      case "Отменено": return { dot: "dot-red", icon: "✕" };
      default: return { dot: "dot-gray", icon: "•" };
    }
  };

  let html = statuses.map(st => {
    const meta = getStatusMeta(st);
    const customColor = sanitizeHexColor((state.statusColors && state.statusColors[st]) || '');
    const dotStyle = customColor ? `background-color: ${customColor}; box-shadow: 0 0 6px ${customColor};` : '';
    return `
      <div style="display:flex;align-items:center;position:relative;" data-status="${escapeHtml(st)}">
        <button type="button" class="status-opt-btn" style="flex:1;padding-right:26px;" onclick="selectNewStatus(this.closest('[data-status]').dataset.status)">
          <span class="st-dot ${meta.dot}" style="${dotStyle}"></span>
          <span>${escapeHtml(st)}</span>
          <span class="st-icon" style="${customColor ? `color:${customColor};` : ''}">${meta.icon}</span>
        </button>
        <button type="button" class="status-del-btn" style="position:absolute;right:3px;" title="Удалить статус «${escapeHtml(st)}» из списков" onclick="event.stopPropagation(); deleteStatus(this.closest('[data-status]').dataset.status)">✕</button>
      </div>
    `;
  }).join("");

  html += `
    <button type="button" class="status-opt-btn status-opt-empty" onclick="selectNewStatus('')">
      <span class="st-dot dot-gray"></span>
      <span>~пусто~</span>
      <span class="st-icon">∅</span>
    </button>
    <button type="button" class="status-opt-btn status-opt-custom" onclick="promptCustomStatus()">
      <span>✏️ Свой статус...</span>
    </button>
  `;

  listEl.innerHTML = html;
}

function openStatusPickerForSession(id, anchorEl, fallbackPoint) {
  if (!id) return;
  hideContextMenu();
  state.isBatchStatusPicker = false;
  state.statusPopupTargetId = id;

  const popup = document.getElementById("statusPickerPopup");
  if (!popup) return;
  renderStatusPickerPopup();

  let anchor = fallbackPoint || { x: window.scrollX + 120, y: window.scrollY + 120 };
  if (anchorEl && typeof anchorEl.getBoundingClientRect === "function") {
    const rect = anchorEl.getBoundingClientRect();
    if (rect.width > 0 || rect.height > 0) {
      anchor = rect;
    }
  }
  positionFloatingPopover(popup, anchor, "block");

  // Focus popup to enable Esc key handling
  popup.setAttribute("tabindex", "-1");
  popup.focus();
}

function onStatusPillClick(e, id) {
  e.preventDefault();
  e.stopPropagation();
  openStatusPickerForSession(id, e.currentTarget, { x: e.pageX, y: e.pageY });
}

async function selectNewStatus(newStatus) {
  if (newStatus && !state.statuses.includes(newStatus)) {
    state.statuses.push(newStatus);
    updateStatusSelect();
  }

  if (state.isBatchStatusPicker) {
    const ids = Array.from(state.selectedBatchIds);
    hideStatusPopup();
    if (ids.length === 0) return;

    try {
      await apiFetch("/api/sessions/batch", {
        method: "PATCH",
        body: JSON.stringify({ ids, field: "status", value: newStatus }),
      });
      state.selectedBatchIds.clear();
      await refreshData();
    } catch (err) {
      showToast("Не удалось изменить статус записей: " + err.message, "error");
    }
    return;
  }

  const id = state.statusPopupTargetId;
  hideStatusPopup();
  if (!id) return;

  try {
    const res = await apiFetch(`/api/sessions/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status: newStatus }),
    });

    // Update in local state immediately for snappy UX, then sync full view/stats
    const s = state.sessions.find(x => x.id === id);
    if (s) {
      s.status = newStatus;
    }
    renderFeed();
    if (state.focusedId === id) {
      renderInspector(s);
    }
    await refreshData();
  } catch (err) {
    showToast("Не удалось изменить статус: " + err.message, "error");
  }
}

async function promptCustomStatus() {
  const isBatch = state.isBatchStatusPicker;
  const id = state.statusPopupTargetId;
  hideStatusPopup();
  if (!isBatch && !id) return;
  pendingStatusCreationTarget = { isBatch, targetId: id };
  openCreateStatusModal("popup");
}

async function deleteType(name) {
  if (!name) return;
  const ok = await openConfirmModal({
    title: "Удаление типа",
    message: `Удалить тип «${name}» из списков выбора?\n(В существующих записях этот тип сохранится обычным текстом)`,
    confirmLabel: "Удалить",
    danger: true,
  });
  if (!ok) return;

  try {
    const res = await apiFetch(`/api/types/${encodeURIComponent(name)}`, {
      method: "DELETE",
    });
    if (res && Array.isArray(res.types)) {
      state.types = res.types;
    } else {
      state.types = state.types.filter(t => t !== name);
    }
    if (state.selectedTypes) {
      state.selectedTypes.delete(name);
    }
    renderTypesFilter();
    updateTypeDatalist();
    updateTypeSelect();
    renderSettingsManageLists();
    await refreshData();
  } catch (err) {
    showToast("Ошибка удаления типа: " + err.message, "error");
  }
}

async function deleteStatus(name) {
  if (!name) return;
  const ok = await openConfirmModal({
    title: "Удаление статуса",
    message: `Удалить статус «${name}» из списков выбора?\n(В существующих записях этот статус сохранится обычным текстом)`,
    confirmLabel: "Удалить",
    danger: true,
  });
  if (!ok) return;

  try {
    const res = await apiFetch(`/api/statuses/${encodeURIComponent(name)}`, {
      method: "DELETE",
    });
    if (res && Array.isArray(res.statuses)) {
      state.statuses = res.statuses;
    } else {
      state.statuses = state.statuses.filter(s => s !== name);
    }
    hideStatusPopup();
    updateStatusSelect();
    renderSettingsManageLists();
    await refreshData();
  } catch (err) {
    showToast("Ошибка удаления статуса: " + err.message, "error");
  }
}

function renderSettingsManageLists() {
  const typesContainer = document.getElementById("settingsTypesChips");
  if (typesContainer) {
    typesContainer.innerHTML = (state.types || []).map(t => `
      <span class="manage-tag-chip" data-name="${escapeHtml(t)}">
        <span>${escapeHtml(t)}</span>
        <button type="button" title="Удалить из списков выбора" onclick="deleteType(this.closest('[data-name]').dataset.name)">✕</button>
      </span>
    `).join("") || '<span style="color:var(--text-dim);font-size:0.75rem;">Нет доступных типов</span>';
  }

  const statusesContainer = document.getElementById("settingsStatusesChips");
  if (statusesContainer) {
    statusesContainer.innerHTML = (state.statuses || []).map(st => `
      <span class="manage-tag-chip" data-name="${escapeHtml(st)}">
        <span>${escapeHtml(st)}</span>
        <button type="button" title="Удалить из списков выбора" onclick="deleteStatus(this.closest('[data-name]').dataset.name)">✕</button>
      </span>
    `).join("") || '<span style="color:var(--text-dim);font-size:0.75rem;">Нет доступных статусов</span>';
  }
}

function hideStatusPopup() {
  const popup = document.getElementById("statusPickerPopup");
  if (popup) popup.style.display = "none";
  state.statusPopupTargetId = null;
  state.isBatchStatusPicker = false;
}

function hideContextMenu() {
  const menu = document.getElementById("rowContextMenu");
  if (menu) menu.style.display = "none";
  state.contextTargetId = null;
}

function initOutsideClickDismiss() {
  document.addEventListener("click", (e) => {
    if (!e.target.closest("#statusPickerPopup") && !e.target.closest(".status-pill")) {
      hideStatusPopup();
    }
    if (!e.target.closest("#rowContextMenu") && !e.target.closest(".row-more-btn")) {
      hideContextMenu();
    }
  });

  window.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      hideStatusPopup();
      hideContextMenu();
    }
  });
}

// ----------------- CONTEXT MENU ACTIONS -----------------

function ctxEdit() {
  hideContextMenu();
  editFocusedSession();
}

function ctxChangeStatus(e) {
  if (e) {
    e.preventDefault();
    e.stopPropagation();
  }
  const id = state.contextTargetId || state.focusedId;
  const fallbackPt = state.lastContextMenuPoint;
  hideContextMenu();
  if (!id) return;
  const row = document.querySelector(`.session-row[data-id="${id}"]`);
  const pill = row ? row.querySelector(".status-pill") : null;
  const anchorEl = (pill && pill.offsetParent !== null) ? pill : row;
  openStatusPickerForSession(id, anchorEl, fallbackPt);
}

function ctxDuplicate() {
  hideContextMenu();
  duplicateFocusedSession();
}

function ctxMoveToCalendar() {
  const id = state.contextTargetId || state.focusedId;
  hideContextMenu();
  if (id) {
    openMoveCalendarModal([id]);
  }
}

function ctxDelete() {
  hideContextMenu();
  deleteFocusedSession();
}

// ----------------- CALENDAR NAVIGATION & SYNCHRONIZATION -----------------

function prevMonth() {
  state.calMonth--;
  if (state.calMonth < 0) {
    state.calMonth = 11;
    state.calYear--;
  }
  if (state.currentPeriod === "month") {
    const bounds = getMonthBounds(state.calYear, state.calMonth);
    state.rangeStart = toISODate(bounds.first);
    state.rangeEnd = toISODate(bounds.last);
    refreshData();
    savePeriodState();
  } else {
    renderMiniCalendar();
  }
}

function nextMonth() {
  state.calMonth++;
  if (state.calMonth > 11) {
    state.calMonth = 0;
    state.calYear++;
  }
  if (state.currentPeriod === "month") {
    const bounds = getMonthBounds(state.calYear, state.calMonth);
    state.rangeStart = toISODate(bounds.first);
    state.rangeEnd = toISODate(bounds.last);
    refreshData();
    savePeriodState();
  } else {
    renderMiniCalendar();
  }
}

function goTodayMonth() {
  const now = getEffectiveDate();
  state.calYear = now.getFullYear();
  state.calMonth = now.getMonth();
  setPeriod("today");
}

function selectCalendarDate(iso) {
  const todayISO = toISODate(getEffectiveDate());
  state.currentPage = 1;

  if (iso === todayISO) {
    setPeriod("today");
    return;
  }

  // Toggle if already selected single day
  if (state.currentPeriod === "day" && state.selectedDate === iso) {
    setPeriod("month");
    return;
  }

  // Day clicked that is NOT today -> deactivates all top preset buttons!
  state.currentPeriod = "day";
  state.selectedDate = iso;
  state.rangeStart = null;
  state.rangeEnd = null;

  syncPeriodButtons();
  renderMiniCalendar();
  refreshData();
  savePeriodState();
}

function selectCalendarWeek(monISO, sunISO) {
  state.currentPage = 1;
  const curWeek = getWeekBounds(new Date());
  const curMonISO = toISODate(curWeek.monday);
  const curSunISO = toISODate(curWeek.sunday);

  if (monISO === curMonISO && sunISO === curSunISO) {
    setPeriod("week");
  } else {
    state.currentPeriod = "range";
    state.rangeStart = monISO;
    state.rangeEnd = sunISO;
    state.selectedDate = null;
    syncPeriodButtons();
    renderMiniCalendar();
    refreshData();
    savePeriodState();
  }
}

function savePeriodState() {
  try {
    const data = {
      period: state.currentPeriod,
      selectedDate: state.selectedDate,
      rangeStart: state.rangeStart,
      rangeEnd: state.rangeEnd,
      calYear: state.calYear,
      calMonth: state.calMonth,
    };
    localStorage.setItem("mycal_period_state", JSON.stringify(data));
  } catch (e) {
    console.warn("Could not save period state:", e);
  }
}

function getSavedPeriodState() {
  try {
    const raw = localStorage.getItem("mycal_period_state");
    if (raw) {
      const parsed = JSON.parse(raw);
      if (parsed && typeof parsed.period === "string") {
        return parsed;
      }
    }
  } catch (e) {
    console.warn("Could not parse saved period state:", e);
  }
  return null;
}

function restoreSavedPeriod(options = {}) {
  const saved = getSavedPeriodState();
  if (!saved) {
    setPeriod("month", options);
    return;
  }

  const validPeriods = ["all", "today", "week", "month", "day", "range"];
  if (!validPeriods.includes(saved.period)) {
    setPeriod("month", options);
    return;
  }

  if (saved.period === "all") {
    setPeriod("all", options);
  } else if (saved.period === "today") {
    setPeriod("today", options);
  } else if (saved.period === "week") {
    setPeriod("week", options);
  } else if (saved.period === "month") {
    if (Number.isInteger(saved.calYear) && Number.isInteger(saved.calMonth) && saved.calMonth >= 0 && saved.calMonth <= 11) {
      state.calYear = saved.calYear;
      state.calMonth = saved.calMonth;
    }
    setPeriod("month", options);
  } else if (saved.period === "day" && saved.selectedDate && /^\d{4}-\d{2}-\d{2}$/.test(saved.selectedDate)) {
    const y = parseInt(saved.selectedDate.slice(0, 4), 10);
    const m = parseInt(saved.selectedDate.slice(5, 7), 10) - 1;
    if (!isNaN(y) && !isNaN(m)) {
      state.calYear = y;
      state.calMonth = m;
    }
    state.currentPeriod = "day";
    state.selectedDate = saved.selectedDate;
    state.rangeStart = null;
    state.rangeEnd = null;
    state.currentPage = 1;
    syncPeriodButtons();
    renderMiniCalendar();
    if (!options.skipRefresh) {
      refreshData();
    }
    savePeriodState();
  } else if (saved.period === "range" && saved.rangeStart && saved.rangeEnd && /^\d{4}-\d{2}-\d{2}$/.test(saved.rangeStart) && /^\d{4}-\d{2}-\d{2}$/.test(saved.rangeEnd)) {
    const y = parseInt(saved.rangeStart.slice(0, 4), 10);
    const m = parseInt(saved.rangeStart.slice(5, 7), 10) - 1;
    if (!isNaN(y) && !isNaN(m)) {
      state.calYear = y;
      state.calMonth = m;
    }
    setPeriod("range", { start: saved.rangeStart, end: saved.rangeEnd, skipRefresh: options.skipRefresh });
  } else {
    setPeriod("month", options);
  }
}

function setPeriod(p, options = {}) {
  state.currentPeriod = p;
  state.currentPage = 1;

  const today = getEffectiveDate();
  const todayISO = toISODate(today);

  if (p === "today") {
    state.selectedDate = todayISO;
    state.rangeStart = null;
    state.rangeEnd = null;
    state.calYear = today.getFullYear();
    state.calMonth = today.getMonth();
  } else if (p === "week") {
    const bounds = getWeekBounds(today);
    state.selectedDate = null;
    state.rangeStart = toISODate(bounds.monday);
    state.rangeEnd = toISODate(bounds.sunday);
    state.calYear = today.getFullYear();
    state.calMonth = today.getMonth();
  } else if (p === "month") {
    state.selectedDate = null;
    const bounds = getMonthBounds(state.calYear, state.calMonth);
    state.rangeStart = toISODate(bounds.first);
    state.rangeEnd = toISODate(bounds.last);
  } else if (p === "all") {
    // Crucial requirement: No date selected in calendar!
    state.selectedDate = null;
    state.rangeStart = null;
    state.rangeEnd = null;
  } else if (p === "range") {
    if (options.start && options.end) {
      state.rangeStart = options.start;
      state.rangeEnd = options.end;
    }
    state.selectedDate = null;
  }

  syncPeriodButtons();
  renderMiniCalendar();
  if (!options.skipRefresh) {
    refreshData();
  }
  savePeriodState();
}

function syncPeriodButtons() {
  const todayISO = toISODate(getEffectiveDate());
  const curWeek = getWeekBounds(getEffectiveDate());
  const curMonISO = toISODate(curWeek.monday);
  const curSunISO = toISODate(curWeek.sunday);

  document.querySelectorAll(".period-tabs .tab-btn, .mobile-period-bar .tab-btn").forEach(btn => {
    const p = btn.dataset.period;
    let active = false;

    if (state.currentPeriod === "all" && p === "all") {
      active = true;
    } else if (state.currentPeriod === "today" && p === "today") {
      active = true;
    } else if (state.currentPeriod === "week" && p === "week") {
      active = true;
    } else if (state.currentPeriod === "month" && p === "month") {
      active = true;
    } else if (state.currentPeriod === "range") {
      if (state.rangeStart === curMonISO && state.rangeEnd === curSunISO) {
        if (p === "week") active = true;
      } else {
        if (p === "range") active = true;
      }
    } else if (state.currentPeriod === "day") {
      if (state.selectedDate === todayISO && p === "today") {
        active = true;
      }
      // If clicked day is not today, all buttons are inactive!
    }

    btn.classList.toggle("active", active);
  });

  document.querySelectorAll('.tab-btn[data-period="range"]').forEach(rangeBtn => {
    if (state.currentPeriod === "range" && state.rangeStart && state.rangeEnd && (state.rangeStart !== curMonISO || state.rangeEnd !== curSunISO)) {
      rangeBtn.textContent = `Период: ${formatShortDate(state.rangeStart)}–${formatShortDate(state.rangeEnd)}`;
    } else {
      rangeBtn.textContent = rangeBtn.closest(".mobile-period-bar") ? "Период 📅" : "Период";
    }
  });
}

// ----------------- PAGINATION CONTROLS -----------------

function setPageSize(size) {
  state.pageSize = size;
  state.currentPage = 1;
  localStorage.setItem("mycal_page_size", size);
  document.querySelectorAll(".size-pill").forEach(p => {
    p.classList.toggle("active", p.dataset.size == size);
  });
  renderFeed();
}

function changePage(delta) {
  const size = parseInt(state.pageSize, 10);
  if (!size) return;
  const totalPages = Math.ceil(state.sessions.length / size);
  const newPage = state.currentPage + delta;
  if (newPage >= 1 && newPage <= totalPages) {
    state.currentPage = newPage;
    renderFeed();
    const feed = document.getElementById("sessionFeed");
    if (feed) feed.scrollTop = 0;
  }
}

// ----------------- CUSTOM RANGE PICKER MODAL -----------------

function openRangeModal() {
  if (state.rangeStart && state.rangeEnd) {
    state.modalRangeStart = state.rangeStart;
    state.modalRangeEnd = state.rangeEnd;
  } else {
    const today = new Date();
    state.modalRangeStart = toISODate(today);
    state.modalRangeEnd = toISODate(today);
  }

  state.dualCalYear = state.calYear;
  state.dualCalMonth = state.calMonth;

  document.getElementById("rangeStartInput").value = state.modalRangeStart;
  document.getElementById("rangeEndInput").value = state.modalRangeEnd;

  updateRangeInputWeekdays();
  renderDualCalendars();
  openModal("modalRangePicker");
}

function updateRangeInputWeekdays() {
  const sWk = document.getElementById("rangeStartWeekday");
  const eWk = document.getElementById("rangeEndWeekday");
  const summary = document.getElementById("rangeSummaryText");

  if (sWk) sWk.textContent = state.modalRangeStart ? `(${getWeekdayShort(state.modalRangeStart)})` : "";
  if (eWk) eWk.textContent = state.modalRangeEnd ? `(${getWeekdayShort(state.modalRangeEnd)})` : "";

  if (summary) {
    if (state.modalRangeStart && state.modalRangeEnd) {
      const d1 = new Date(state.modalRangeStart + "T00:00:00");
      const d2 = new Date(state.modalRangeEnd + "T00:00:00");
      const diffMs = Math.abs(d2 - d1);
      const diffDays = Math.round(diffMs / 86400000) + 1;
      summary.textContent = `${diffDays} дн. (с ${formatISODate(state.modalRangeStart)} по ${formatISODate(state.modalRangeEnd)})`;
    } else {
      summary.textContent = "выберите начало и конец диапазона";
    }
  }
}

function onRangeInputChange() {
  const sVal = document.getElementById("rangeStartInput").value;
  const eVal = document.getElementById("rangeEndInput").value;
  if (sVal) state.modalRangeStart = sVal;
  if (eVal) state.modalRangeEnd = eVal;

  if (state.modalRangeStart && state.modalRangeEnd && state.modalRangeStart > state.modalRangeEnd) {
    const tmp = state.modalRangeStart;
    state.modalRangeStart = state.modalRangeEnd;
    state.modalRangeEnd = tmp;
    document.getElementById("rangeStartInput").value = state.modalRangeStart;
    document.getElementById("rangeEndInput").value = state.modalRangeEnd;
  }

  updateRangeInputWeekdays();
  renderDualCalendars();
}

function shiftDualCalendars(delta) {
  state.dualCalMonth += delta;
  if (state.dualCalMonth > 11) {
    state.dualCalMonth = 0;
    state.dualCalYear++;
  } else if (state.dualCalMonth < 0) {
    state.dualCalMonth = 11;
    state.dualCalYear--;
  }
  renderDualCalendars();
}

function renderDualCalendars() {
  const monthNames = [
    "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
    "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"
  ];

  // Left calendar
  const leftY = state.dualCalYear;
  const leftM = state.dualCalMonth;
  const titleLeft = document.getElementById("dualCalTitleLeft");
  if (titleLeft) titleLeft.textContent = `${monthNames[leftM]} ${leftY}`;
  renderDualCalGrid("dualGridLeft", leftY, leftM);

  // Right calendar (next month)
  let rightY = leftY;
  let rightM = leftM + 1;
  if (rightM > 11) {
    rightM = 0;
    rightY++;
  }
  const titleRight = document.getElementById("dualCalTitleRight");
  if (titleRight) titleRight.textContent = `${monthNames[rightM]} ${rightY}`;
  renderDualCalGrid("dualGridRight", rightY, rightM);
}

function renderDualCalGrid(elementId, year, month) {
  const grid = document.getElementById(elementId);
  if (!grid) return;

  const dayHeaders = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];
  let html = dayHeaders.map(d => `<span class="dual-day-header">${d}</span>`).join("");

  const firstDay = new Date(year, month, 1);
  let startDayOfWeek = (firstDay.getDay() + 6) % 7;
  const daysInMonth = new Date(year, month + 1, 0).getDate();
  const daysInPrevMonth = new Date(year, month, 0).getDate();

  const todayISO = toISODate(new Date());

  // Prev month padding
  for (let i = startDayOfWeek - 1; i >= 0; i--) {
    const d = daysInPrevMonth - i;
    html += `<span class="dual-day-cell other-month">${d}</span>`;
  }

  // Days in month
  for (let d = 1; d <= daysInMonth; d++) {
    const iso = `${year}-${String(month + 1).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
    const isToday = (iso === todayISO);

    let inRange = false;
    let isStart = false;
    let isEnd = false;

    if (state.modalRangeStart && state.modalRangeEnd) {
      if (iso >= state.modalRangeStart && iso <= state.modalRangeEnd) {
        inRange = true;
      }
      if (iso === state.modalRangeStart) isStart = true;
      if (iso === state.modalRangeEnd) isEnd = true;
    } else if (state.modalRangeStart) {
      if (iso === state.modalRangeStart) isStart = true;
    }

    const classes = ["dual-day-cell"];
    if (isToday) classes.push("today");
    if (inRange) classes.push("in-range");
    if (isStart) classes.push("range-start");
    if (isEnd) classes.push("range-end");

    html += `<span class="${classes.join(' ')}" onclick="onDualCalDayClick('${iso}')">${d}</span>`;
  }

  // Next month padding
  const totalCells = startDayOfWeek + daysInMonth;
  const remainder = (7 - (totalCells % 7)) % 7;
  for (let i = 1; i <= remainder; i++) {
    html += `<span class="dual-day-cell other-month">${i}</span>`;
  }

  grid.innerHTML = html;
}

function onDualCalDayClick(iso) {
  if (!state.modalRangeStart || (state.modalRangeStart && state.modalRangeEnd)) {
    state.modalRangeStart = iso;
    state.modalRangeEnd = null;
  } else {
    if (iso < state.modalRangeStart) {
      state.modalRangeEnd = state.modalRangeStart;
      state.modalRangeStart = iso;
    } else {
      state.modalRangeEnd = iso;
    }
  }

  document.getElementById("rangeStartInput").value = state.modalRangeStart || "";
  document.getElementById("rangeEndInput").value = state.modalRangeEnd || "";

  updateRangeInputWeekdays();
  renderDualCalendars();
}

function applyPresetRange(preset) {
  const now = new Date();
  let start = "";
  let end = "";

  switch (preset) {
    case "today":
      start = toISODate(now);
      end = toISODate(now);
      break;
    case "this_week": {
      const b = getWeekBounds(now);
      start = toISODate(b.monday);
      end = toISODate(b.sunday);
      break;
    }
    case "last_week": {
      const prevWeekDate = new Date(now);
      prevWeekDate.setDate(now.getDate() - 7);
      const b = getWeekBounds(prevWeekDate);
      start = toISODate(b.monday);
      end = toISODate(b.sunday);
      break;
    }
    case "this_month": {
      const b = getMonthBounds(now.getFullYear(), now.getMonth());
      start = toISODate(b.first);
      end = toISODate(b.last);
      break;
    }
    case "last_month": {
      let m = now.getMonth() - 1;
      let y = now.getFullYear();
      if (m < 0) { m = 11; y--; }
      const b = getMonthBounds(y, m);
      start = toISODate(b.first);
      end = toISODate(b.last);
      break;
    }
    case "last_7_days": {
      const past7 = new Date(now);
      past7.setDate(now.getDate() - 6);
      start = toISODate(past7);
      end = toISODate(now);
      break;
    }
    case "last_30_days": {
      const past30 = new Date(now);
      past30.setDate(now.getDate() - 29);
      start = toISODate(past30);
      end = toISODate(now);
      break;
    }
    case "this_year": {
      start = `${now.getFullYear()}-01-01`;
      end = `${now.getFullYear()}-12-31`;
      break;
    }
  }

  state.modalRangeStart = start;
  state.modalRangeEnd = end;

  if (start) {
    const sDate = new Date(start + "T00:00:00");
    state.dualCalYear = sDate.getFullYear();
    state.dualCalMonth = sDate.getMonth();
  }

  document.getElementById("rangeStartInput").value = start;
  document.getElementById("rangeEndInput").value = end;

  updateRangeInputWeekdays();
  renderDualCalendars();
}

function confirmCustomRange() {
  const s = document.getElementById("rangeStartInput").value;
  const e = document.getElementById("rangeEndInput").value;

  if (!s || !e) {
    showToast("Пожалуйста, укажите обе даты: 'От' и 'До'", "warning");
    return;
  }

  let start = s;
  let end = e;
  if (start > end) {
    start = e;
    end = s;
  }

  closeModal("modalRangePicker");
  setPeriod("range", { start, end });
}

// ----------------- YEARLY CALENDAR MODAL -----------------

function openYearCalendar() {
  state.yearViewYear = state.calYear;
  openModal("modalYearCalendar");
  loadAndRenderYearCalendar();
}

function changeYearView(delta) {
  state.yearViewYear += delta;
  loadAndRenderYearCalendar();
}

function onYearInputNumberChange(val) {
  const y = parseInt(val, 10);
  if (!isNaN(y) && y >= 1970 && y <= 2100) {
    state.yearViewYear = y;
    loadAndRenderYearCalendar();
  }
}

function goCurrentYear() {
  state.yearViewYear = new Date().getFullYear();
  loadAndRenderYearCalendar();
}

async function loadAndRenderYearCalendar() {
  const grid = document.getElementById("yearMonthsGrid");
  const title = document.getElementById("modalYearTitle");
  if (title) title.textContent = `${state.yearViewYear} год`;
  const yrInput = document.getElementById("yearInputNumber");
  if (yrInput) yrInput.value = state.yearViewYear;

  if (grid) {
    grid.innerHTML = '<div style="grid-column: 1/-1; text-align: center; padding: 40px; color: var(--text-dim);">Загрузка записей за год...</div>';
  }

  try {
    const start = `${state.yearViewYear}-01-01`;
    const end = `${state.yearViewYear}-12-31`;
    const data = await apiFetch(`/api/sessions?start=${start}&end=${end}`);
    const sessions = data.sessions || [];
    state.yearViewSessions = sessions;

    const countBadge = document.getElementById("yearTotalSessionsBadge");
    const hoursBadge = document.getElementById("yearTotalHoursBadge");
    if (countBadge) countBadge.textContent = `${data.count} записей`;
    if (hoursBadge) hoursBadge.textContent = `${data.total_hours.toFixed(1)} ч`;

    const monthCounts = new Array(12).fill(0);
    const eventDatesSet = new Set();

    for (const s of sessions) {
      const d = sessionDate(s);
      if (d) {
        eventDatesSet.add(d);
        const m = parseInt(d.slice(5, 7), 10) - 1;
        if (m >= 0 && m < 12) {
          monthCounts[m]++;
        }
      }
    }

    const monthNames = [
      "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
      "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"
    ];
    const dayHeaders = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];
    const todayISO = toISODate(new Date());

    let html = "";
    for (let m = 0; m < 12; m++) {
      const count = monthCounts[m];
      const countText = count > 0 ? `${count} зап.` : '0';

      html += `
        <div class="year-month-card">
          <div class="year-month-hdr" onclick="jumpToMonth(${state.yearViewYear}, ${m})" title="Перейти к ${monthNames[m]} ${state.yearViewYear}">
            <span class="year-month-name">${monthNames[m]}</span>
            <span class="year-month-badge">${countText}</span>
          </div>
          <div class="year-month-grid">
            ${dayHeaders.map(dh => `<span class="year-day-header">${dh}</span>`).join("")}
      `;

      const firstDay = new Date(state.yearViewYear, m, 1);
      const startDow = (firstDay.getDay() + 6) % 7;
      const daysInMonth = new Date(state.yearViewYear, m + 1, 0).getDate();
      const daysInPrevMonth = new Date(state.yearViewYear, m, 0).getDate();

      // Prev month padding
      for (let i = startDow - 1; i >= 0; i--) {
        const pd = daysInPrevMonth - i;
        html += `<span class="year-day-cell other-month">${pd}</span>`;
      }

      // Days of month
      for (let d = 1; d <= daysInMonth; d++) {
        const iso = `${state.yearViewYear}-${String(m + 1).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
        const isToday = (iso === todayISO);
        const hasEv = eventDatesSet.has(iso);

        const classes = ["year-day-cell"];
        if (isToday) classes.push("today");
        if (hasEv) classes.push("has-events");

        html += `<span class="${classes.join(' ')}" onclick="jumpToDay('${iso}')" title="${formatISODate(iso)}${hasEv ? ' (есть записи)' : ''}">${d}</span>`;
      }

      // Next month padding
      const totalCells = startDow + daysInMonth;
      const remainder = (7 - (totalCells % 7)) % 7;
      for (let i = 1; i <= remainder; i++) {
        html += `<span class="year-day-cell other-month">${i}</span>`;
      }

      html += `
          </div>
        </div>
      `;
    }

    if (grid) grid.innerHTML = html;
  } catch (err) {
    if (grid) {
      grid.innerHTML = `<div style="grid-column: 1/-1; text-align: center; padding: 30px; color: var(--accent-red);">Ошибка загрузки: ${escapeHtml(err.message)}</div>`;
    }
  }
}

function jumpToMonth(year, month) {
  state.calYear = year;
  state.calMonth = month;
  closeModal("modalYearCalendar");
  setPeriod("month");
}

function jumpToDay(iso) {
  const y = parseInt(iso.slice(0, 4), 10);
  const m = parseInt(iso.slice(5, 7), 10) - 1;
  state.calYear = y;
  state.calMonth = m;
  closeModal("modalYearCalendar");
  selectCalendarDate(iso);
}

function toggleTypeFilter(t) {
  const allTypes = getAllAvailableTypes();
  if (state.selectedTypes === null) {
    // Currently all types are active/visible: uncheck t
    state.selectedTypes = new Set(allTypes);
    state.selectedTypes.delete(t);
  } else if (state.selectedTypes.has(t)) {
    // Currently t is active: uncheck it
    state.selectedTypes.delete(t);
  } else {
    // Currently t is inactive: check it
    state.selectedTypes.add(t);
    // If all types are now selected, normalize to null (no filter constraint)
    if (allTypes.length > 0 && state.selectedTypes.size >= allTypes.length) {
      state.selectedTypes = null;
    }
  }
  renderFiltersSidebar();
  refreshData();
}

function toggleTypeStatsFilter(t) {
  const allTypes = getAllAvailableTypes();
  if (state.selectedStatsTypes === null) {
    // Currently all types are counted in stats: uncheck t
    state.selectedStatsTypes = new Set(allTypes);
    state.selectedStatsTypes.delete(t);
  } else if (state.selectedStatsTypes.has(t)) {
    // Currently t is counted: uncheck it
    state.selectedStatsTypes.delete(t);
  } else {
    // Currently t is not counted: check it
    state.selectedStatsTypes.add(t);
    if (allTypes.length > 0 && state.selectedStatsTypes.size >= allTypes.length) {
      state.selectedStatsTypes = null;
    }
  }
  renderFiltersSidebar();
  refreshData();
}

function removeTypeFilter(t) {
  if (state.selectedTypes !== null) {
    state.selectedTypes.delete(t);
    const allTypes = getAllAvailableTypes();
    if (state.selectedTypes.size === 0 || (allTypes.length > 0 && state.selectedTypes.size >= allTypes.length)) {
      state.selectedTypes = null;
    }
    renderFiltersSidebar();
    refreshData();
  }
}

function toggleAllTypes(checkAll) {
  if (checkAll) {
    state.selectedTypes = null; // all active
  } else {
    state.selectedTypes = new Set(); // none active
  }
  renderFiltersSidebar();
  refreshData();
}

function toggleAllTypesStats(checkAll) {
  if (checkAll) {
    state.selectedStatsTypes = null; // all counted
  } else {
    state.selectedStatsTypes = new Set(); // none counted
  }
  renderFiltersSidebar();
  refreshData();
}

function toggleStatusFilter(st) {
  const allStatuses = getAllAvailableStatuses();
  if (state.selectedStatuses === null) {
    // Currently all statuses are active/visible: uncheck st
    state.selectedStatuses = new Set(allStatuses);
    state.selectedStatuses.delete(st);
  } else if (state.selectedStatuses.has(st)) {
    // Currently st is active: uncheck it
    state.selectedStatuses.delete(st);
  } else {
    // Currently st is inactive: check it
    state.selectedStatuses.add(st);
    if (allStatuses.length > 0 && state.selectedStatuses.size >= allStatuses.length) {
      state.selectedStatuses = null;
    }
  }
  renderFiltersSidebar();
  refreshData();
}

function toggleStatusStatsFilter(st) {
  const allStatuses = getAllAvailableStatuses();
  if (state.selectedStatsStatuses === null) {
    // Currently all statuses are counted in stats: uncheck st
    state.selectedStatsStatuses = new Set(allStatuses);
    state.selectedStatsStatuses.delete(st);
  } else if (state.selectedStatsStatuses.has(st)) {
    // Currently st is counted: uncheck it
    state.selectedStatsStatuses.delete(st);
  } else {
    // Currently st is not counted: check it
    state.selectedStatsStatuses.add(st);
    if (allStatuses.length > 0 && state.selectedStatsStatuses.size >= allStatuses.length) {
      state.selectedStatsStatuses = null;
    }
  }
  renderFiltersSidebar();
  refreshData();
}

function removeStatusFilter(st) {
  if (state.selectedStatuses !== null) {
    state.selectedStatuses.delete(st);
    const allStatuses = getAllAvailableStatuses();
    if (state.selectedStatuses.size === 0 || (allStatuses.length > 0 && state.selectedStatuses.size >= allStatuses.length)) {
      state.selectedStatuses = null;
    }
    renderFiltersSidebar();
    refreshData();
  }
}

function toggleAllStatuses(checkAll) {
  if (checkAll) {
    state.selectedStatuses = null; // all active
  } else {
    state.selectedStatuses = new Set(); // none active
  }
  renderFiltersSidebar();
  refreshData();
}

function toggleAllStatusesStats(checkAll) {
  if (checkAll) {
    state.selectedStatsStatuses = null; // all counted
  } else {
    state.selectedStatsStatuses = new Set(); // none counted
  }
  renderFiltersSidebar();
  refreshData();
}

function toggleTypeRow(t) {
  if (!state.prevTypeState) state.prevTypeState = {};
  const allTypes = getAllAvailableTypes();
  const isShown = isTypeSelected(t);
  const isCounted = isTypeCounted(t);

  if (isShown || isCounted) {
    state.prevTypeState[t] = { shown: isShown, counted: isCounted };

    if (state.selectedTypes === null) {
      state.selectedTypes = new Set(allTypes);
    }
    state.selectedTypes.delete(t);

    if (state.selectedStatsTypes === null) {
      state.selectedStatsTypes = new Set(allTypes);
    }
    state.selectedStatsTypes.delete(t);
  } else {
    const prev = state.prevTypeState[t] || { shown: true, counted: true };

    if (prev.shown) {
      if (state.selectedTypes !== null) {
        state.selectedTypes.add(t);
        if (allTypes.length > 0 && state.selectedTypes.size >= allTypes.length) {
          state.selectedTypes = null;
        }
      }
    } else {
      if (state.selectedTypes === null) {
        state.selectedTypes = new Set(allTypes);
      }
      state.selectedTypes.delete(t);
    }

    if (prev.counted) {
      if (state.selectedStatsTypes !== null) {
        state.selectedStatsTypes.add(t);
        if (allTypes.length > 0 && state.selectedStatsTypes.size >= allTypes.length) {
          state.selectedStatsTypes = null;
        }
      }
    } else {
      if (state.selectedStatsTypes === null) {
        state.selectedStatsTypes = new Set(allTypes);
      }
      state.selectedStatsTypes.delete(t);
    }
  }

  renderFiltersSidebar();
  refreshData();
}

function toggleStatusRow(st) {
  if (!state.prevStatusState) state.prevStatusState = {};
  const allStatuses = getAllAvailableStatuses();
  const isShown = isStatusSelected(st);
  const isCounted = isStatusCounted(st);

  if (isShown || isCounted) {
    state.prevStatusState[st] = { shown: isShown, counted: isCounted };

    if (state.selectedStatuses === null) {
      state.selectedStatuses = new Set(allStatuses);
    }
    state.selectedStatuses.delete(st);

    if (state.selectedStatsStatuses === null) {
      state.selectedStatsStatuses = new Set(allStatuses);
    }
    state.selectedStatsStatuses.delete(st);
  } else {
    const prev = state.prevStatusState[st] || { shown: true, counted: true };

    if (prev.shown) {
      if (state.selectedStatuses !== null) {
        state.selectedStatuses.add(st);
        if (allStatuses.length > 0 && state.selectedStatuses.size >= allStatuses.length) {
          state.selectedStatuses = null;
        }
      }
    } else {
      if (state.selectedStatuses === null) {
        state.selectedStatuses = new Set(allStatuses);
      }
      state.selectedStatuses.delete(st);
    }

    if (prev.counted) {
      if (state.selectedStatsStatuses !== null) {
        state.selectedStatsStatuses.add(st);
        if (allStatuses.length > 0 && state.selectedStatsStatuses.size >= allStatuses.length) {
          state.selectedStatsStatuses = null;
        }
      }
    } else {
      if (state.selectedStatsStatuses === null) {
        state.selectedStatsStatuses = new Set(allStatuses);
      }
      state.selectedStatsStatuses.delete(st);
    }
  }

  renderFiltersSidebar();
  refreshData();
}

function toggleAllTypesShowHeader() {
  const noneShown = state.selectedTypes !== null && state.selectedTypes.size === 0;
  if (!noneShown) {
    toggleAllTypes(false);
  } else {
    toggleAllTypes(true);
  }
}

function toggleAllTypesStatsHeader() {
  const noneCounted = state.selectedStatsTypes !== null && state.selectedStatsTypes.size === 0;
  if (!noneCounted) {
    toggleAllTypesStats(false);
  } else {
    toggleAllTypesStats(true);
  }
}

function toggleAllStatusesShowHeader() {
  const noneShown = state.selectedStatuses !== null && state.selectedStatuses.size === 0;
  if (!noneShown) {
    toggleAllStatuses(false);
  } else {
    toggleAllStatuses(true);
  }
}

function toggleAllStatusesStatsHeader() {
  const noneCounted = state.selectedStatsStatuses !== null && state.selectedStatsStatuses.size === 0;
  if (!noneCounted) {
    toggleAllStatusesStats(false);
  } else {
    toggleAllStatusesStats(true);
  }
}

// ======================== FILTER PROFILES ========================

async function fetchFilterProfiles() {
  try {
    const data = await apiFetch("/api/filter-profiles");
    state.filterProfiles = data.profiles || {};
    updateFilterProfilesUI();
  } catch (e) {
    console.warn("Could not load filter profiles:", e);
  }
}

function updateFilterProfilesUI() {
  const selects = [
    document.getElementById("filterProfileSelect"),
    document.getElementById("modalFilterProfileSelect"),
  ];

  const profileNames = Object.keys(state.filterProfiles || {}).sort((a, b) => a.localeCompare(b, "ru"));

  selects.forEach(sel => {
    if (!sel) return;
    const currentVal = sel.value || state.activeFilterProfile || "";
    let html = `<option value="">(Профиль не выбран)</option>`;
    profileNames.forEach(name => {
      html += `<option value="${escapeHtml(name)}">${escapeHtml(name)}</option>`;
    });
    sel.innerHTML = html;
    if (state.filterProfiles && state.filterProfiles[currentVal]) {
      sel.value = currentVal;
    } else if (state.activeFilterProfile && state.filterProfiles && state.filterProfiles[state.activeFilterProfile]) {
      sel.value = state.activeFilterProfile;
    } else {
      sel.value = "";
    }
  });

  const hasActive = !!(state.activeFilterProfile && state.filterProfiles && state.filterProfiles[state.activeFilterProfile]);
  const btnDeleteSidebar = document.getElementById("btnDeleteFilterProfile");
  if (btnDeleteSidebar) {
    btnDeleteSidebar.style.display = hasActive ? "inline-block" : "none";
  }
  const btnDeleteModal = document.getElementById("modalBtnDeleteFilterProfile");
  if (btnDeleteModal) {
    btnDeleteModal.style.display = hasActive ? "inline-block" : "none";
  }
}

function onFilterProfileChange(profileName) {
  state.activeFilterProfile = profileName || "";
  updateFilterProfilesUI();
  if (!profileName) return;

  const profile = state.filterProfiles ? state.filterProfiles[profileName] : null;
  if (!profile) return;

  applyFilterProfile(profile);
}

function applyFilterProfile(p) {
  if (!p) return;

  // Types
  if (!p.types || p.types.includes("__all__")) {
    state.selectedTypes = null;
  } else if (p.types.includes("__none__")) {
    state.selectedTypes = new Set();
  } else {
    state.selectedTypes = new Set(p.types);
  }

  // Stats Types
  if (!p.stats_types || p.stats_types.includes("__all__")) {
    state.selectedStatsTypes = null;
  } else if (p.stats_types.includes("__none__")) {
    state.selectedStatsTypes = new Set();
  } else {
    state.selectedStatsTypes = new Set(p.stats_types);
  }

  // Statuses
  if (!p.statuses || p.statuses.includes("__all__")) {
    state.selectedStatuses = null;
  } else if (p.statuses.includes("__none__")) {
    state.selectedStatuses = new Set();
  } else {
    state.selectedStatuses = new Set(p.statuses);
  }

  // Stats Statuses
  if (!p.stats_statuses || p.stats_statuses.includes("__all__")) {
    state.selectedStatsStatuses = null;
  } else if (p.stats_statuses.includes("__none__")) {
    state.selectedStatsStatuses = new Set();
  } else {
    state.selectedStatsStatuses = new Set(p.stats_statuses);
  }

  // Cash
  state.filterCash = p.cash_mode || "all";
  state.filterMinCash = (p.min_cash !== undefined && p.min_cash !== null && p.min_cash !== "") ? parseFloat(p.min_cash) : null;
  state.filterMaxCash = (p.max_cash !== undefined && p.max_cash !== null && p.max_cash !== "") ? parseFloat(p.max_cash) : null;

  // Series
  state.filterSeries = p.series || "all";

  // Duration
  state.filterMinDur = (p.min_dur && p.min_dur > 0) ? p.min_dur : null;
  state.filterMaxDur = (p.max_dur && p.max_dur > 0) ? p.max_dur : null;

  // Time
  state.filterTimeFrom = p.time_from || "";
  state.filterTimeTo = p.time_to || "";

  // Only uncounted
  state.onlyUncounted = !!p.only_uncounted;

  // Search
  state.searchQuery = p.search_query || "";
  const sInp = document.getElementById("topSearchInput") || document.getElementById("searchInput");
  if (sInp) sInp.value = state.searchQuery;

  // Period
  if (p.period) {
    if (p.period.startsWith("custom:") || p.period.startsWith("range:")) {
      const parts = p.period.split(":");
      if (parts.length >= 3 && /^\d{4}-\d{2}-\d{2}$/.test(parts[1]) && /^\d{4}-\d{2}-\d{2}$/.test(parts[2])) {
        const y = parseInt(parts[1].slice(0, 4), 10);
        const m = parseInt(parts[1].slice(5, 7), 10) - 1;
        if (!isNaN(y) && !isNaN(m)) {
          state.calYear = y;
          state.calMonth = m;
        }
        setPeriod("range", { start: parts[1], end: parts[2], skipRefresh: true });
      } else {
        setPeriod("range", { skipRefresh: true });
      }
    } else if (p.period.startsWith("day:")) {
      const parts = p.period.split(":");
      if (parts.length >= 2 && /^\d{4}-\d{2}-\d{2}$/.test(parts[1])) {
        const y = parseInt(parts[1].slice(0, 4), 10);
        const m = parseInt(parts[1].slice(5, 7), 10) - 1;
        if (!isNaN(y) && !isNaN(m)) {
          state.calYear = y;
          state.calMonth = m;
        }
        state.selectedDate = parts[1];
        setPeriod("day", { skipRefresh: true });
      } else {
        setPeriod("today", { skipRefresh: true });
      }
    } else {
      setPeriod(p.period, { skipRefresh: true });
    }
  }

  // Sync inputs
  const minCashInp = document.getElementById("filterMinCashInput");
  if (minCashInp) minCashInp.value = state.filterMinCash !== null ? state.filterMinCash : "";
  const maxCashInp = document.getElementById("filterMaxCashInput");
  if (maxCashInp) maxCashInp.value = state.filterMaxCash !== null ? state.filterMaxCash : "";
  const minDurInp = document.getElementById("filterMinDurInput");
  if (minDurInp) minDurInp.value = state.filterMinDur !== null ? state.filterMinDur : "";
  const maxDurInp = document.getElementById("filterMaxDurInput");
  if (maxDurInp) maxDurInp.value = state.filterMaxDur !== null ? state.filterMaxDur : "";
  const timeFromInp = document.getElementById("filterTimeFromInput");
  if (timeFromInp) timeFromInp.value = state.filterTimeFrom || "";
  const timeToInp = document.getElementById("filterTimeToInput");
  if (timeToInp) timeToInp.value = state.filterTimeTo || "";

  renderFiltersSidebar();
  renderActiveFiltersBar();
  refreshData();

  // If modal is open, re-populate modal inputs and lists
  const modalFilter = document.getElementById("modalFilter");
  if (modalFilter && modalFilter.open) {
    openFilterModal();
  }
}

function saveCurrentFilterProfile() {
  const currentName = state.activeFilterProfile || "";
  openInAppInputModal({
    title: "Сохранить профиль фильтров",
    label: "Название профиля:",
    placeholder: "Например: Рабочие задачи, Записи с кэшем...",
    initialValue: currentName,
    isMultiLine: false,
    onConfirm: async (val) => {
      const name = (val || "").trim();
      if (!name) return;

      const profile = {
        name: name,
        types: state.selectedTypes === null ? ["__all__"] : (state.selectedTypes.size === 0 ? ["__none__"] : Array.from(state.selectedTypes)),
        stats_types: state.selectedStatsTypes === null ? ["__all__"] : (state.selectedStatsTypes.size === 0 ? ["__none__"] : Array.from(state.selectedStatsTypes)),
        statuses: state.selectedStatuses === null ? ["__all__"] : (state.selectedStatuses.size === 0 ? ["__none__"] : Array.from(state.selectedStatuses)),
        stats_statuses: state.selectedStatsStatuses === null ? ["__all__"] : (state.selectedStatsStatuses.size === 0 ? ["__none__"] : Array.from(state.selectedStatsStatuses)),
        cash_mode: state.filterCash || "all",
        min_cash: state.filterMinCash !== null ? String(state.filterMinCash) : "",
        max_cash: state.filterMaxCash !== null ? String(state.filterMaxCash) : "",
        series: state.filterSeries || "all",
        min_dur: state.filterMinDur !== null ? Number(state.filterMinDur) : 0,
        max_dur: state.filterMaxDur !== null ? Number(state.filterMaxDur) : 0,
        time_from: state.filterTimeFrom || "",
        time_to: state.filterTimeTo || "",
        only_uncounted: !!state.onlyUncounted,
        search_query: state.searchQuery || "",
        period: state.currentPeriod || "month",
      };

      try {
        const resp = await apiFetch("/api/filter-profiles", {
          method: "POST",
          body: JSON.stringify(profile),
        });
        if (resp && resp.profiles) {
          state.filterProfiles = resp.profiles;
        } else {
          state.filterProfiles[name] = profile;
        }
        state.activeFilterProfile = name;
        updateFilterProfilesUI();
      } catch (err) {
        showToast("Ошибка сохранения профиля: " + err.message, "error");
      }
    }
  });
}

async function deleteCurrentFilterProfile() {
  const name = state.activeFilterProfile;
  if (!name) return;

  const ok = await openConfirmModal({
    title: "Удаление профиля фильтров",
    message: `Удалить профиль фильтров «${name}»?`,
    confirmLabel: "Удалить",
    danger: true,
  });
  if (!ok) return;

  try {
    const resp = await apiFetch(`/api/filter-profiles/${encodeURIComponent(name)}`, {
      method: "DELETE",
    });
    if (resp && resp.profiles) {
      state.filterProfiles = resp.profiles;
    } else {
      delete state.filterProfiles[name];
    }
    state.activeFilterProfile = "";
    updateFilterProfilesUI();
  } catch (err) {
    showToast("Ошибка удаления профиля: " + err.message, "error");
  }
}

function toggleOnlyUncountedFilter() {
  state.onlyUncounted = !state.onlyUncounted;
  renderFiltersSidebar();
  renderActiveFiltersBar();
  refreshData();
}

function setCashFilter(mode) {
  state.filterCash = mode;
  renderFiltersSidebar();
  refreshData();
}

function setSeriesFilter(mode) {
  state.filterSeries = mode;
  renderFiltersSidebar();
  refreshData();
}

function clearCashRangeFilter() {
  state.filterMinCash = null;
  state.filterMaxCash = null;
  const minInp = document.getElementById("filterMinCashInput");
  const maxInp = document.getElementById("filterMaxCashInput");
  if (minInp) minInp.value = "";
  if (maxInp) maxInp.value = "";
  renderFiltersSidebar();
  refreshData();
}

function clearDurationFilter() {
  state.filterMinDur = null;
  state.filterMaxDur = null;
  const minInp = document.getElementById("filterMinDurInput");
  const maxInp = document.getElementById("filterMaxDurInput");
  if (minInp) minInp.value = "";
  if (maxInp) maxInp.value = "";
  renderFiltersSidebar();
  refreshData();
}

function clearTimeRangeFilter() {
  state.filterTimeFrom = "";
  state.filterTimeTo = "";
  const fromInp = document.getElementById("filterTimeFromInput");
  const toInp = document.getElementById("filterTimeToInput");
  if (fromInp) fromInp.value = "";
  if (toInp) toInp.value = "";
  renderFiltersSidebar();
  refreshData();
}

function clearSearchFilter() {
  state.searchQuery = "";
  const inp = document.getElementById("topSearchInput");
  if (inp) inp.value = "";
  renderFiltersSidebar();
  refreshData();
}

function clearAllFilters() {
  state.selectedTypes = null;
  state.selectedStatsTypes = null;
  state.selectedStatuses = null;
  state.selectedStatsStatuses = null;
  state.onlyUncounted = false;
  state.filterCash = "all";
  state.filterSeries = "all";
  state.filterMinCash = null;
  state.filterMaxCash = null;
  state.filterMinDur = null;
  state.filterMaxDur = null;
  state.filterTimeFrom = "";
  state.filterTimeTo = "";
  state.searchQuery = "";

  const searchInp = document.getElementById("topSearchInput");
  if (searchInp) searchInp.value = "";
  const minCashInp = document.getElementById("filterMinCashInput");
  if (minCashInp) minCashInp.value = "";
  const maxCashInp = document.getElementById("filterMaxCashInput");
  if (maxCashInp) maxCashInp.value = "";
  const minDurInp = document.getElementById("filterMinDurInput");
  if (minDurInp) minDurInp.value = "";
  const maxDurInp = document.getElementById("filterMaxDurInput");
  if (maxDurInp) maxDurInp.value = "";
  const timeFromInp = document.getElementById("filterTimeFromInput");
  if (timeFromInp) timeFromInp.value = "";
  const timeToInp = document.getElementById("filterTimeToInput");
  if (timeToInp) timeToInp.value = "";

  checkAllModalTypes(true);
  checkAllModalStatuses(true);
  checkAllModalTypesCounted(true);
  checkAllModalStatusesCounted(true);
  state.activeFilterProfile = "";
  updateFilterProfilesUI();

  renderFiltersSidebar();
  renderActiveFiltersBar();
  persistWebFilterState(true);
  refreshData();
}

function restoreSavedFilter(p) {
  if (!p) return false;

  // Types
  if (!p.types || p.types.includes("__all__")) {
    state.selectedTypes = null;
  } else if (p.types.includes("__none__")) {
    state.selectedTypes = new Set();
  } else {
    state.selectedTypes = new Set(p.types);
  }

  // Stats Types
  if (!p.stats_types || p.stats_types.includes("__all__")) {
    state.selectedStatsTypes = null;
  } else if (p.stats_types.includes("__none__")) {
    state.selectedStatsTypes = new Set();
  } else {
    state.selectedStatsTypes = new Set(p.stats_types);
  }

  // Statuses
  if (!p.statuses || p.statuses.includes("__all__")) {
    state.selectedStatuses = null;
  } else if (p.statuses.includes("__none__")) {
    state.selectedStatuses = new Set();
  } else {
    state.selectedStatuses = new Set(p.statuses);
  }

  // Stats Statuses
  if (!p.stats_statuses || p.stats_statuses.includes("__all__")) {
    state.selectedStatsStatuses = null;
  } else if (p.stats_statuses.includes("__none__")) {
    state.selectedStatsStatuses = new Set();
  } else {
    state.selectedStatsStatuses = new Set(p.stats_statuses);
  }

  // Cash
  state.filterCash = p.cash_mode || "all";
  state.filterMinCash = (p.min_cash !== undefined && p.min_cash !== null && p.min_cash !== "") ? parseFloat(p.min_cash) : null;
  state.filterMaxCash = (p.max_cash !== undefined && p.max_cash !== null && p.max_cash !== "") ? parseFloat(p.max_cash) : null;

  // Series
  state.filterSeries = p.series || "all";

  // Duration
  state.filterMinDur = (p.min_dur && p.min_dur > 0) ? p.min_dur : null;
  state.filterMaxDur = (p.max_dur && p.max_dur > 0) ? p.max_dur : null;

  // Time
  state.filterTimeFrom = p.time_from || "";
  state.filterTimeTo = p.time_to || "";

  // Only uncounted
  state.onlyUncounted = !!p.only_uncounted;

  // Search
  state.searchQuery = p.search_query || "";
  const sInp = document.getElementById("topSearchInput") || document.getElementById("searchInput");
  if (sInp) sInp.value = state.searchQuery;

  // Sync inputs
  const minCashInp = document.getElementById("filterMinCashInput");
  if (minCashInp) minCashInp.value = state.filterMinCash !== null ? state.filterMinCash : "";
  const maxCashInp = document.getElementById("filterMaxCashInput");
  if (maxCashInp) maxCashInp.value = state.filterMaxCash !== null ? state.filterMaxCash : "";
  const minDurInp = document.getElementById("filterMinDurInput");
  if (minDurInp) minDurInp.value = state.filterMinDur !== null ? state.filterMinDur : "";
  const maxDurInp = document.getElementById("filterMaxDurInput");
  if (maxDurInp) maxDurInp.value = state.filterMaxDur !== null ? state.filterMaxDur : "";
  const timeFromInp = document.getElementById("filterTimeFromInput");
  if (timeFromInp) timeFromInp.value = state.filterTimeFrom || "";
  const timeToInp = document.getElementById("filterTimeToInput");
  if (timeToInp) timeToInp.value = state.filterTimeTo || "";

  if (p.name) {
    state.activeFilterProfile = p.name;
    updateFilterProfilesUI();
  }

  // Period
  if (p.period) {
    if (p.period.startsWith("custom:") || p.period.startsWith("range:")) {
      const parts = p.period.split(":");
      if (parts.length >= 3 && /^\d{4}-\d{2}-\d{2}$/.test(parts[1]) && /^\d{4}-\d{2}-\d{2}$/.test(parts[2])) {
        const y = parseInt(parts[1].slice(0, 4), 10);
        const m = parseInt(parts[1].slice(5, 7), 10) - 1;
        if (!isNaN(y) && !isNaN(m)) {
          state.calYear = y;
          state.calMonth = m;
        }
        setPeriod("range", { start: parts[1], end: parts[2], skipRefresh: true });
      } else {
        setPeriod("range", { skipRefresh: true });
      }
    } else if (p.period.startsWith("day:")) {
      const parts = p.period.split(":");
      if (parts.length >= 2 && /^\d{4}-\d{2}-\d{2}$/.test(parts[1])) {
        const y = parseInt(parts[1].slice(0, 4), 10);
        const m = parseInt(parts[1].slice(5, 7), 10) - 1;
        if (!isNaN(y) && !isNaN(m)) {
          state.calYear = y;
          state.calMonth = m;
        }
        state.selectedDate = parts[1];
        setPeriod("day", { skipRefresh: true });
      } else {
        setPeriod("today", { skipRefresh: true });
      }
    } else {
      setPeriod(p.period, { skipRefresh: true });
    }
  } else {
    restoreSavedPeriod({ skipRefresh: true });
  }

  renderFiltersSidebar();
  renderActiveFiltersBar();
  return true;
}

function getCurrentFilterProfile() {
  const hasFilterCriteria = getActiveFiltersCount() > 0;
  const hasCustomPeriod = state.currentPeriod && state.currentPeriod !== "month";
  const hasActiveProfile = !!state.activeFilterProfile;

  if (!hasFilterCriteria && !hasCustomPeriod && !hasActiveProfile) {
    return null;
  }

  let periodVal = state.currentPeriod || "month";
  if (state.currentPeriod === "range" && state.rangeStart && state.rangeEnd) {
    periodVal = `custom:${state.rangeStart}:${state.rangeEnd}`;
  } else if (state.currentPeriod === "day" && state.selectedDate) {
    periodVal = `day:${state.selectedDate}`;
  }

  return {
    name: state.activeFilterProfile || "",
    types: state.selectedTypes === null ? ["__all__"] : (state.selectedTypes.size === 0 ? ["__none__"] : Array.from(state.selectedTypes)),
    stats_types: state.selectedStatsTypes === null ? ["__all__"] : (state.selectedStatsTypes.size === 0 ? ["__none__"] : Array.from(state.selectedStatsTypes)),
    statuses: state.selectedStatuses === null ? ["__all__"] : (state.selectedStatuses.size === 0 ? ["__none__"] : Array.from(state.selectedStatuses)),
    stats_statuses: state.selectedStatsStatuses === null ? ["__all__"] : (state.selectedStatsStatuses.size === 0 ? ["__none__"] : Array.from(state.selectedStatsStatuses)),
    cash_mode: state.filterCash || "all",
    min_cash: state.filterMinCash !== null ? String(state.filterMinCash) : "",
    max_cash: state.filterMaxCash !== null ? String(state.filterMaxCash) : "",
    series: state.filterSeries || "all",
    min_dur: state.filterMinDur !== null ? Number(state.filterMinDur) : 0,
    max_dur: state.filterMaxDur !== null ? Number(state.filterMaxDur) : 0,
    time_from: state.filterTimeFrom || "",
    time_to: state.filterTimeTo || "",
    only_uncounted: !!state.onlyUncounted,
    search_query: state.searchQuery || "",
    period: periodVal,
  };
}

let persistFilterTimeout = null;

let lastPersistedFilterJSON = null;

function persistWebFilterState(immediate = false) {
  if (!state.initialLoadDone) return;

  const profile = getCurrentFilterProfile();
  const serialized = profile ? JSON.stringify(profile) : "";
  if (!immediate && serialized === lastPersistedFilterJSON) {
    return;
  }
  lastPersistedFilterJSON = serialized;

  try {
    if (profile) {
      localStorage.setItem("mycal_last_filter", serialized);
    } else {
      localStorage.removeItem("mycal_last_filter");
    }
  } catch (e) {
    console.warn("Could not write to localStorage:", e);
  }

  if (persistFilterTimeout) {
    clearTimeout(persistFilterTimeout);
    persistFilterTimeout = null;
  }

  const sendToServer = async () => {
    try {
      if (profile) {
        await apiFetch("/api/last-filter", {
          method: "POST",
          body: JSON.stringify({ last_filter: profile }),
        });
      } else {
        await apiFetch("/api/last-filter", {
          method: "DELETE",
        });
      }
    } catch (e) {
      console.warn("Could not persist filter to server:", e);
    }
  };

  if (immediate) {
    sendToServer();
  } else {
    persistFilterTimeout = setTimeout(sendToServer, 300);
  }
}

function quickSetDurationFilter(min, max) {
  state.filterMinDur = min > 0 ? min : null;
  state.filterMaxDur = max > 0 ? max : null;
  const minInp = document.getElementById("filterMinDurInput");
  const maxInp = document.getElementById("filterMaxDurInput");
  if (minInp) minInp.value = min > 0 ? min : "";
  if (maxInp) maxInp.value = max > 0 ? max : "";
  refreshData();
}

function onFilterRangeInput() {
  const minCashInp = document.getElementById("filterMinCashInput");
  const maxCashInp = document.getElementById("filterMaxCashInput");
  const minDurInp = document.getElementById("filterMinDurInput");
  const maxDurInp = document.getElementById("filterMaxDurInput");
  const timeFromInp = document.getElementById("filterTimeFromInput");
  const timeToInp = document.getElementById("filterTimeToInput");

  state.filterMinCash = minCashInp && minCashInp.value.trim() !== "" ? parseFloat(minCashInp.value) : null;
  state.filterMaxCash = maxCashInp && maxCashInp.value.trim() !== "" ? parseFloat(maxCashInp.value) : null;
  state.filterMinDur = minDurInp && minDurInp.value.trim() !== "" ? parseInt(minDurInp.value, 10) : null;
  state.filterMaxDur = maxDurInp && maxDurInp.value.trim() !== "" ? parseInt(maxDurInp.value, 10) : null;
  state.filterTimeFrom = timeFromInp ? timeFromInp.value.trim() : "";
  state.filterTimeTo = timeToInp ? timeToInp.value.trim() : "";

  debounce(refreshData, 300)();
}

function onSearchInput(val) {
  state.searchQuery = val.trim();
  debounce(refreshData, 250)();
}

// ======================== BATCH SELECTION & OPERATIONS ========================

function onToggleRowSelect(e, id) {
  if (e.target.checked) {
    state.selectedBatchIds.add(id);
  } else {
    state.selectedBatchIds.delete(id);
  }
  const row = document.querySelector(`.session-row[data-id="${id}"]`);
  if (row) {
    row.classList.toggle("batch-selected", e.target.checked);
  }
  updateBatchUI();
}

function toggleSelectAllFiltered() {
  const allFilteredIds = state.sessions.map(s => s.id);
  if (allFilteredIds.length === 0) return;

  const allSelected = allFilteredIds.every(id => state.selectedBatchIds.has(id));
  if (allSelected) {
    state.selectedBatchIds.clear();
  } else {
    allFilteredIds.forEach(id => state.selectedBatchIds.add(id));
  }
  renderFeed();
}

function clearSelection() {
  state.selectedBatchIds.clear();
  renderFeed();
}

function updateBatchUI() {
  const bar = document.getElementById("batchActionBar");
  const countEl = document.getElementById("batchCountBadge");
  const btnSelectAllIcon = document.getElementById("btnSelectAllIcon");
  const count = state.selectedBatchIds.size;

  if (bar) {
    bar.style.display = count > 0 ? "flex" : "none";
  }
  if (countEl) {
    countEl.textContent = `Выбрано: ${count}`;
  }
  if (btnSelectAllIcon) {
    const allFiltered = state.sessions.length > 0 && state.sessions.every(s => state.selectedBatchIds.has(s.id));
    btnSelectAllIcon.textContent = allFiltered ? "☑️" : "☐";
  }
}

function openBatchStatusPicker(e) {
  e.preventDefault();
  e.stopPropagation();
  if (state.selectedBatchIds.size === 0) return;

  hideContextMenu();
  state.isBatchStatusPicker = true;
  state.statusPopupTargetId = null;

  const btn = e.currentTarget;
  const rect = btn.getBoundingClientRect();
  const popup = document.getElementById("statusPickerPopup");

  renderStatusPickerPopup();
  positionFloatingPopover(popup, rect, "block");

  popup.setAttribute("tabindex", "-1");
  popup.focus();
}

function openColorPickerModalForIds(ids, isBatch) {
  if (!Array.isArray(ids) || ids.length === 0) return;
  state.colorPickerTargetIds = ids;
  state.colorPickerIsBatch = !!isBatch;

  const sub = document.getElementById("batchColorCountSub");
  if (sub) sub.textContent = `Будет изменено записей: ${ids.length}`;

  // Determine common current color across target sessions to highlight active swatch
  const selectedSessions = state.sessions.filter(s => ids.includes(s.id));
  let activeColor = null;
  if (selectedSessions.length > 0) {
    const firstColor = (selectedSessions[0].color || "").toLowerCase();
    if (selectedSessions.every(s => (s.color || "").toLowerCase() === firstColor)) {
      activeColor = firstColor;
    }
  }
  const presetColors = ["", "#ef4444", "#f97316", "#eab308", "#22c55e", "#06b6d4", "#3b82f6", "#a855f7", "#ec4899", "#64748b"];
  document.querySelectorAll("#batchColorSwatches .color-swatch-btn").forEach(btn => {
    if (activeColor === null) {
      btn.classList.remove("active");
    } else if (btn.tagName.toLowerCase() === "label") {
      btn.classList.toggle("active", Boolean(activeColor && !presetColors.includes(activeColor)));
    } else {
      btn.classList.toggle("active", (btn.getAttribute("data-color") || "").toLowerCase() === activeColor);
    }
  });
  const customInp = document.getElementById("batchCustomColorInput");
  if (customInp && activeColor && activeColor.startsWith("#") && activeColor.length === 7) {
    customInp.value = activeColor;
  }

  openModal("modalBatchColor");
}

function openBatchColorPicker(e) {
  if (e) {
    e.preventDefault();
    e.stopPropagation();
  }
  if (state.selectedBatchIds.size > 0) {
    openColorPickerModalForIds(Array.from(state.selectedBatchIds), true);
  } else if (state.focusedId) {
    openColorPickerModalForIds([state.focusedId], false);
  }
}

async function applyBatchColor(color) {
  const ids = (Array.isArray(state.colorPickerTargetIds) && state.colorPickerTargetIds.length > 0)
    ? state.colorPickerTargetIds
    : Array.from(state.selectedBatchIds);
  const wasBatch = state.colorPickerIsBatch;
  if (ids.length === 0) return;
  try {
    await apiFetch("/api/sessions/batch", {
      method: "PATCH",
      body: JSON.stringify({ ids, field: "color", value: color }),
    });
    closeModal("modalBatchColor");
    state.colorPickerTargetIds = null;
    state.colorPickerIsBatch = false;
    if (wasBatch) {
      state.selectedBatchIds.clear();
    }
    await refreshData();
  } catch (err) {
    showToast("Не удалось обновить цвет записей: " + err.message, "error");
  }
}

async function toggleBatchStatsAccounting() {
  const ids = Array.from(state.selectedBatchIds);
  if (ids.length === 0) return;

  const selectedSessions = state.sessions.filter(s => ids.includes(s.id));
  const anyAccounted = selectedSessions.some(s => !s.no_stats);
  const targetNoStats = anyAccounted;

  try {
    await apiFetch("/api/sessions/batch", {
      method: "PATCH",
      body: JSON.stringify({ ids, field: "no_stats", value: targetNoStats }),
    });
    state.selectedBatchIds.clear();
    await refreshData();
  } catch (err) {
    showToast("Не удалось обновить учёт записей: " + err.message, "error");
  }
}

function openBatchEditFieldModal() {
  if (state.selectedBatchIds.size === 0) return;
  const count = state.selectedBatchIds.size;
  const sub = document.getElementById("batchEditSub");
  if (sub) sub.textContent = `Будет изменено записей: ${count}`;

  const select = document.getElementById("batchFieldSelect");
  if (select) {
    select.value = "status";
  }
  onBatchFieldSelectChange("status");
  openModal("modalBatchEditField");
}

function onBatchFieldSelectChange(field) {
  const container = document.getElementById("batchValueContainer");
  if (!container) return;

  switch (field) {
    case "status":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новый статус:</label>
        <select id="batchFieldValue" class="form-select">
          ${state.statuses.map(st => `<option value="${escapeHtml(st)}">${escapeHtml(st)}</option>`).join("")}
          <option value="">~пусто~</option>
        </select>
      `;
      break;
    case "cash":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новый кэш:</label>
        <input type="text" id="batchFieldValue" class="form-input" value="0.0" placeholder="0.0">
      `;
      break;
    case "name":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новое наименование:</label>
        <input type="text" id="batchFieldValue" class="form-input" required placeholder="Название события">
      `;
      break;
    case "type":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новый тип записи:</label>
        <select id="batchFieldValue" class="form-select">
          ${state.types.map(t => `<option value="${escapeHtml(t)}">${escapeHtml(t)}</option>`).join("")}
        </select>
      `;
      break;
    case "time": {
      const hours = Array.from({ length: 24 }, (_, i) => `${String(i).padStart(2, "0")}:00`);
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новое время начала (ЧЧ:ММ):</label>
        <select id="batchFieldValue" class="form-select">
          ${hours.map(h => `<option value="${h}" ${h === "10:00" ? "selected" : ""}>${h}</option>`).join("")}
        </select>
      `;
      break;
    }
    case "duration":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новая длительность (в минутах):</label>
        <input type="number" id="batchFieldValue" class="form-input" min="1" max="1440" required value="60">
      `;
      break;
    case "date":
      const today = new Date().toISOString().slice(0, 10);
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новая дата (перенос записей):</label>
        <input type="date" id="batchFieldValue" class="form-input" required value="${today}">
      `;
      break;
    case "notes":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Новый комментарий / заметка:</label>
        <textarea id="batchFieldValue" class="form-textarea" rows="3" placeholder="Текст комментария"></textarea>
      `;
      break;
    case "no_stats":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Учёт в статистике:</label>
        <select id="batchFieldValue" class="form-select">
          <option value="false">Да (учитывать в статистике)</option>
          <option value="true">Нет (исключить из статистики)</option>
        </select>
      `;
      break;
    case "color":
      container.innerHTML = `
        <label for="batchFieldValue" class="form-label">Цвет подсветки (HEX):</label>
        <input type="text" id="batchFieldValue" class="form-input" placeholder="#06b6d4 или пусто для сброса">
      `;
      break;
  }
  const input = document.getElementById("batchFieldValue");
  if (input) input.focus();
}

async function handleBatchEditSubmit(e) {
  e.preventDefault();
  const ids = Array.from(state.selectedBatchIds);
  if (ids.length === 0) return;

  const field = document.getElementById("batchFieldSelect").value;
  const valEl = document.getElementById("batchFieldValue");
  let value = valEl ? valEl.value : "";

  if (field === "cash") {
    const parsedCash = parseStrictCash(value);
    if (parsedCash === null) {
      showToast("Некорректный формат кэша (ожидается число, например 1500 или -250.5)", "warning");
      return;
    }
    value = parsedCash;
  } else if (field === "duration") {
    const parsedDur = parseStrictDuration(value);
    if (parsedDur === null) {
      showToast("Некорректная длительность (ожидается целое неотрицательное число минут)", "warning");
      return;
    }
    value = parsedDur;
  } else if (field === "no_stats") {
    value = (value === "true");
  }

  try {
    const res = await apiFetch("/api/sessions/batch", {
      method: "PATCH",
      body: JSON.stringify({ ids, field, value }),
    });
    closeModal("modalBatchEditField");
    state.selectedBatchIds.clear();
    await fetchTypes();
    await refreshData();
  } catch (err) {
    showToast("Ошибка группового изменения: " + err.message, "error");
  }
}

function openBatchDeleteModal() {
  if (state.selectedBatchIds.size === 0) return;
  const count = state.selectedBatchIds.size;
  const countEl = document.getElementById("batchDelCount");
  if (countEl) countEl.textContent = count;

  const listEl = document.getElementById("batchDelList");
  const selectedSessions = state.sessions.filter(s => state.selectedBatchIds.has(s.id));

  let html = "";
  for (const s of selectedSessions) {
    html += `
      <div class="batch-del-item">
        <span class="batch-del-item-name">${escapeHtml(s.name)}</span>
        <span class="batch-del-item-meta">${formatISODate(sessionDate(s))} ${s.time} • ${escapeHtml(s.type || '(без типа)')}</span>
      </div>
    `;
  }
  if (listEl) listEl.innerHTML = html;
  openModal("modalBatchDelete");
}

async function confirmBatchDelete() {
  const ids = Array.from(state.selectedBatchIds);
  if (ids.length === 0) return;

  try {
    await apiFetch("/api/sessions/batch", {
      method: "DELETE",
      body: JSON.stringify({ ids }),
    });
    closeModal("modalBatchDelete");
    state.selectedBatchIds.clear();
    if (state.focusedId && ids.includes(state.focusedId)) {
      state.focusedId = null;
    }
    await refreshData();
  } catch (err) {
    showToast("Ошибка группового удаления: " + err.message, "error");
  }
}

// ======================== MODAL DIALOGS ========================

function openModal(id) {
  const d = document.getElementById(id);
  if (d && typeof d.showModal === "function") {
    d.showModal();
    document.body.classList.add("modal-open");
  }
}

function closeModal(id) {
  const d = document.getElementById(id);
  if (d && typeof d.close === "function") {
    if (document.activeElement && d.contains(document.activeElement) && typeof document.activeElement.blur === "function") {
      document.activeElement.blur();
    }
    d.close();
    const openModals = document.querySelectorAll("dialog[open]");
    if (openModals.length === 0) {
      document.body.classList.remove("modal-open");
    }
  }
}

// ----------------- ADD / EDIT SESSION -----------------

function updateModalFieldVisibility() {
  const showDate = isFieldVisible("date");
  const showTime = isFieldVisible("time");
  const showName = isFieldVisible("name");
  const showType = isFieldVisible("type");
  const showDur = isFieldVisible("duration");
  const showStatus = isFieldVisible("status");
  const showCash = isFieldVisible("cash");
  const showNotes = isFieldVisible("notes");

  const dateGrp = document.getElementById("formDateGroup");
  const timeGrp = document.getElementById("formTimeGroup");
  const dtRow = document.getElementById("formRowDateTime");
  if (dateGrp) dateGrp.style.display = showDate ? "" : "none";
  if (timeGrp) timeGrp.style.display = showTime ? "" : "none";
  if (dtRow) {
    dtRow.style.display = (!showDate && !showTime) ? "none" : "";
    if (showDate && !showTime) dtRow.style.gridTemplateColumns = "1fr";
    else if (!showDate && showTime) dtRow.style.gridTemplateColumns = "1fr";
    else dtRow.style.gridTemplateColumns = "";
  }

  const nameGrp = document.getElementById("formNameGroup");
  if (nameGrp) nameGrp.style.display = showName ? "" : "none";

  const typeGrp = document.getElementById("formTypeGroup");
  const durGrp = document.getElementById("formDurationGroup");
  const tdRow = document.getElementById("formRowTypeDur");
  if (typeGrp) typeGrp.style.display = showType ? "" : "none";
  if (durGrp) durGrp.style.display = showDur ? "" : "none";
  const durInput = document.getElementById("formDuration");
  if (durInput) {
    if (showDur) {
      durInput.setAttribute("required", "required");
    } else {
      durInput.removeAttribute("required");
    }
  }
  if (tdRow) {
    tdRow.style.display = (!showType && !showDur) ? "none" : "";
    if (showType && !showDur) tdRow.style.gridTemplateColumns = "1fr";
    else if (!showType && showDur) tdRow.style.gridTemplateColumns = "1fr";
    else tdRow.style.gridTemplateColumns = "";
  }

  const statusGrp = document.getElementById("formStatusGroup");
  const cashGrp = document.getElementById("formCashGroup");
  const scRow = document.getElementById("formRowStatusCash");
  if (statusGrp) statusGrp.style.display = showStatus ? "" : "none";
  if (cashGrp) cashGrp.style.display = showCash ? "" : "none";
  if (scRow) {
    scRow.style.display = (!showStatus && !showCash) ? "none" : "";
    if (showStatus && !showCash) scRow.style.gridTemplateColumns = "1fr";
    else if (!showStatus && showCash) scRow.style.gridTemplateColumns = "1fr";
    else scRow.style.gridTemplateColumns = "";
  }

  const notesGrp = document.getElementById("formNotesGroup");
  if (notesGrp) notesGrp.style.display = showNotes ? "" : "none";
}

function selectFormColor(color) {
  const hiddenInp = document.getElementById("formSessionColor");
  if (hiddenInp) hiddenInp.value = color || "";
  document.querySelectorAll("#formColorSwatches .color-swatch-btn").forEach(btn => {
    if (btn.tagName.toLowerCase() === "label") {
      btn.classList.toggle("active", !btn.getAttribute("data-color") && color && !["", "#ef4444", "#f97316", "#eab308", "#22c55e", "#06b6d4", "#3b82f6", "#a855f7", "#ec4899", "#64748b"].includes(color));
    } else {
      btn.classList.toggle("active", (btn.getAttribute("data-color") || "") === (color || ""));
    }
  });
}

function openAddModal() {
  document.getElementById("modalSessionTitle").textContent = "Новая запись";
  document.getElementById("formSessionId").value = "";

  const eff = getEffectiveConfig();
  const todayIso = state.selectedDate || new Date().toISOString().slice(0, 10);
  document.getElementById("formDate").value = todayIso;
  updateTimeSelect("10:00");
  document.getElementById("formName").value = "";
  const defType = eff.default_type || state.types[0] || "Стрельба из лука";
  updateTypeSelect(defType);
  const defDur = (eff.default_duration !== undefined && eff.default_duration !== null) ? eff.default_duration : (state.config.default_duration || 60);
  document.getElementById("formDuration").value = defDur;
  document.getElementById("formCash").value = "0.0";
  updateStatusSelect("Активно");
  document.getElementById("formNotes").value = "";

  const countStatsCb = document.getElementById("formCountInStats");
  if (countStatsCb) countStatsCb.checked = true;
  selectFormColor("");

  document.getElementById("repeatSection").style.display = "block";
  document.getElementById("formRepeat").value = "none";
  const rDays = document.getElementById("repeatDaysGroup");
  if (rDays) rDays.style.display = "none";
  setRepeatDaysPreset("clear");
  document.getElementById("repeatUntilGroup").style.display = "none";
  document.getElementById("seriesEditSection").style.display = "none";

  updateModalFieldVisibility();
  openModal("modalSession");
}

function editFocusedSession() {
  if (!state.focusedId) return;
  const s = state.sessions.find(x => x.id === state.focusedId);
  if (!s) return;

  document.getElementById("modalSessionTitle").textContent = `Редактирование (${s.id})`;
  document.getElementById("formSessionId").value = s.id;
  document.getElementById("formDate").value = sessionDate(s);
  updateTimeSelect(s.time || "10:00");
  document.getElementById("formName").value = s.name;
  updateTypeSelect(s.type);
  document.getElementById("formDuration").value = s.duration;
  document.getElementById("formCash").value = s.cash !== undefined ? s.cash : 0.0;
  updateStatusSelect(s.status !== undefined && s.status !== null ? s.status : "");
  document.getElementById("formNotes").value = s.notes || "";

  const countStatsCb = document.getElementById("formCountInStats");
  if (countStatsCb) countStatsCb.checked = !s.no_stats;
  selectFormColor(s.color || "");

  document.getElementById("repeatSection").style.display = "none"; // cannot change repeat rule in edit
  const isSeries = !!s.series_id;
  const seriesBox = document.getElementById("seriesEditSection");
  seriesBox.style.display = isSeries ? "block" : "none";
  if (isSeries) {
    const seriesSessions = state.sessions.filter(x => x.series_id === s.series_id);
    const totalCount = seriesSessions.length;
    const sDate = sessionDate(s);
    let followingCount = 0;
    for (const x of seriesSessions) {
      const xDate = sessionDate(x);
      if (xDate > sDate || (xDate === sDate && x.id >= s.id)) {
        followingCount++;
      }
    }
    const followText = document.getElementById("editSeriesFollowingText");
    if (followText) followText.textContent = `Эту и все последующие (${followingCount} записей)`;
    const allText = document.getElementById("editSeriesAllText");
    if (allText) allText.textContent = `Всю серию целиком (${totalCount} записей)`;
    const singleRadio = document.querySelector('input[name="editSeriesMode"][value="single"]');
    if (singleRadio) singleRadio.checked = true;
  }

  updateModalFieldVisibility();
  openModal("modalSession");
}

async function editFocusedField(field) {
  if (!state.focusedId) return;
  const s = state.sessions.find(x => x.id === state.focusedId);
  if (!s) return;

  if (field === "date") {
    editFocusedSession();
    return;
  }

  let title = "Редактировать поле";
  let label = "Введите значение:";
  let initial = "";
  let isMulti = false;
  let placeholder = "";

  switch (field) {
    case "name":
      title = "Наименование записи";
      label = "Введите новое название записи:";
      initial = s.name;
      break;
    case "time":
      title = "Время записи";
      label = "Введите новое время записи (ЧЧ:ММ):";
      initial = s.time;
      placeholder = "14:30";
      break;
    case "duration":
      title = "Продолжительность";
      label = "Введите продолжительность в минутах:";
      initial = String(s.duration);
      placeholder = "60";
      break;
    case "cash":
      title = "Кэш";
      label = "Введите значение кэша (₽):";
      initial = String(s.cash !== undefined ? s.cash : 0.0);
      placeholder = "0.0";
      break;
    case "type":
      title = "Тип записи";
      label = "Введите тип записи:";
      initial = s.type;
      break;
    case "notes":
      title = "Комментарий / Заметки";
      label = "Введите комментарий / заметку:";
      initial = s.notes || "";
      isMulti = true;
      break;
  }

  openInAppInputModal({
    title,
    label,
    initialValue: initial,
    isMultiLine: isMulti,
    placeholder,
    onConfirm: async (val) => {
      let newVal = val.trim();
      if (field === "notes") {
        newVal = val;
      }
      try {
        if (field === "cash") {
          const parsedCash = parseStrictCash(newVal);
          if (parsedCash === null) {
            showToast("Некорректный формат кэша (ожидается число)", "warning");
            return;
          }
          newVal = parsedCash;
        } else if (field === "duration") {
          const parsedDur = parseStrictDuration(newVal);
          if (parsedDur === null) {
            showToast("Некорректная длительность (ожидается целое неотрицательное число минут)", "warning");
            return;
          }
          newVal = parsedDur;
        }
        await apiFetch(`/api/sessions/${s.id}/field`, {
          method: "PATCH",
          body: JSON.stringify({ field, value: newVal }),
        });
        if (field === "type") {
          await fetchTypes();
        }
        await refreshData();
      } catch (err) {
        showToast("Ошибка обновления поля: " + err.message, "error");
      }
    }
  });
}

function onRepeatSelectChange(mode) {
  const daysGroup = document.getElementById("repeatDaysGroup");
  const untilGroup = document.getElementById("repeatUntilGroup");
  const untilInput = document.getElementById("formRepeatUntil");
  const dateInput = document.getElementById("formDate");

  if (mode === "none") {
    if (daysGroup) daysGroup.style.display = "none";
    if (untilGroup) untilGroup.style.display = "none";
    setRepeatDaysPreset("clear");
  } else {
    if (daysGroup) daysGroup.style.display = "block";
    if (untilGroup) untilGroup.style.display = "block";

    // Auto-highlight weekday of selected date if no weekdays chosen yet
    const activeDays = document.querySelectorAll("#repeatDaysBar .repeat-day-pill.active");
    if (activeDays.length === 0 && dateInput && dateInput.value) {
      const parts = dateInput.value.split("-").map(Number);
      const dt = new Date(parts[0], parts[1] - 1, parts[2]);
      let dayIso = dt.getDay(); // 0=Sun, 1=Mon...
      if (dayIso === 0) dayIso = 7;
      toggleRepeatDay(dayIso, true);
    }

    if (!untilInput.value) {
      setRepeatUntilPreset("1m");
    }
  }
}

function toggleRepeatDay(dayNum, forceState) {
  const pill = document.querySelector(`#repeatDaysBar .repeat-day-pill[data-day="${dayNum}"]`);
  if (!pill) return;
  if (forceState !== undefined) {
    pill.classList.toggle("active", !!forceState);
  } else {
    pill.classList.toggle("active");
  }
}

function setRepeatDaysPreset(preset) {
  const pills = document.querySelectorAll("#repeatDaysBar .repeat-day-pill");
  pills.forEach(p => {
    const d = parseInt(p.dataset.day, 10);
    if (preset === "workdays") {
      p.classList.toggle("active", d >= 1 && d <= 5);
    } else if (preset === "weekends") {
      p.classList.toggle("active", d === 6 || d === 7);
    } else if (preset === "all") {
      p.classList.add("active");
    } else if (preset === "clear") {
      p.classList.remove("active");
    }
  });
}

function setRepeatUntilPreset(preset) {
  const untilInput = document.getElementById("formRepeatUntil");
  const dateInput = document.getElementById("formDate");
  let baseDate = new Date();
  if (dateInput && dateInput.value) {
    const parts = dateInput.value.split("-").map(Number);
    baseDate = new Date(parts[0], parts[1] - 1, parts[2]);
  }

  let target = new Date(baseDate);
  if (preset === "year_end") {
    target = new Date(baseDate.getFullYear(), 11, 31);
  } else if (preset === "1m") {
    target.setMonth(target.getMonth() + 1);
  } else if (preset === "3m") {
    target.setMonth(target.getMonth() + 3);
  } else if (preset === "6m") {
    target.setMonth(target.getMonth() + 6);
  } else if (preset === "1y") {
    target.setFullYear(target.getFullYear() + 1);
  }

  const y = target.getFullYear();
  const m = String(target.getMonth() + 1).padStart(2, "0");
  const d = String(target.getDate()).padStart(2, "0");
  if (untilInput) untilInput.value = `${y}-${m}-${d}`;
}

async function handleSessionFormSubmit(e) {
  if (e && typeof e.preventDefault === "function") {
    e.preventDefault();
  }
  const id = document.getElementById("formSessionId").value;
  const isEdit = !!id;
  const eff = getEffectiveConfig();

  const date = isFieldVisible("date") ? document.getElementById("formDate").value : (isEdit ? undefined : toISODate(new Date()));
  
  let time = "";
  if (isFieldVisible("time")) {
    const rawTime = (document.getElementById("formTime").value || "").trim();
    const parsed = parseTimeString(rawTime);
    if (!parsed && rawTime !== "") {
      showToast("Не удалось распознать время: «" + rawTime + "». Введите например 14:30, 14 30 или 930.", "warning");
      const fTime = document.getElementById("formTime");
      if (fTime) fTime.focus();
      return;
    }
    time = parsed || (isEdit ? undefined : "10:00");
  } else {
    time = isEdit ? undefined : "";
  }

  const rawName = document.getElementById("formName").value;
  const type = isFieldVisible("type") ? document.getElementById("formType").value : (isEdit ? undefined : (eff.default_type || ""));
  let duration = isFieldVisible("duration") ? parseInt(document.getElementById("formDuration").value, 10) : (isEdit ? undefined : ((eff.default_duration !== undefined && eff.default_duration !== null) ? eff.default_duration : 0));
  if (isNaN(duration)) duration = 0;
  const cash = isFieldVisible("cash") ? parseCash(document.getElementById("formCash").value) : (isEdit ? undefined : 0.0);
  const status = isFieldVisible("status") ? document.getElementById("formStatus").value : (isEdit ? undefined : "");
  const notes = isFieldVisible("notes") ? document.getElementById("formNotes").value : (isEdit ? undefined : "");

  let names = isEdit
    ? [rawName.trim()]
    : rawName.split(/[\n;]/).map(n => n.trim()).filter(Boolean);

  if (names.length === 0) {
    if (notes && !isFieldVisible("name")) {
      names = ["Заметка"];
    } else {
      showToast("Укажите наименование записи", "warning");
      return;
    }
  }

  const countStatsCb = document.getElementById("formCountInStats");
  const no_stats = countStatsCb ? !countStatsCb.checked : false;
  const color = document.getElementById("formSessionColor")?.value || "";

  try {
    if (!isEdit) {
      // Create new session(s) in a single atomic batch request
      const repeat = document.getElementById("formRepeat").value;
      const repeat_until = document.getElementById("formRepeatUntil").value;
      const repeat_days = Array.from(document.querySelectorAll("#repeatDaysBar .repeat-day-pill.active"))
        .map(b => parseInt(b.dataset.day, 10));

      const res = await apiFetch("/api/sessions", {
        method: "POST",
        body: JSON.stringify({ date, time, name: names.join("; "), type, duration, cash, status, notes, repeat, repeat_until, repeat_days, no_stats, color }),
      });
      const lastId = res && res.first_id ? res.first_id : null;
      closeModal("modalSession");
      await fetchTypes(); // refresh types in case a new one was added
      await refreshData();
      if (lastId) setFocusedSession(lastId);
    } else {
      // Update existing session
      const editMode = document.querySelector('input[name="editSeriesMode"]:checked')?.value || "single";

      await apiFetch(`/api/sessions/${id}`, {
        method: "PUT",
        body: JSON.stringify({
          date,
          time,
          name: names[0],
          type,
          duration,
          cash,
          status,
          notes,
          no_stats,
          color,
          series_scope: editMode,
          update_series: editMode === "all" || editMode === "series",
        }),
      });
      closeModal("modalSession");
      await fetchTypes();
      await refreshData();
      setFocusedSession(id);
    }
  } catch (err) {
    showToast("Ошибка сохранения: " + err.message, "error");
  }
}

// ----------------- DELETE SESSION -----------------

function deleteFocusedSession() {
  if (!state.focusedId) return;
  const s = state.sessions.find(x => x.id === state.focusedId);
  if (!s) return;

  document.getElementById("delItemName").textContent = s.name;
  document.getElementById("delItemMeta").textContent = `${formatISODate(sessionDate(s))} ${s.time} • ${formatDuration(s.duration)} • ${s.type || '(без типа)'}`;
  
  const isSeries = !!s.series_id;
  const delSeriesBox = document.getElementById("delSeriesOptions");
  delSeriesBox.style.display = isSeries ? "block" : "none";
  if (isSeries) {
    const seriesSessions = state.sessions.filter(x => x.series_id === s.series_id);
    const totalCount = seriesSessions.length;
    const sDate = sessionDate(s);
    let followingCount = 0;
    for (const x of seriesSessions) {
      const xDate = sessionDate(x);
      if (xDate > sDate || (xDate === sDate && x.id >= s.id)) {
        followingCount++;
      }
    }
    const followText = document.getElementById("delSeriesFollowingText");
    if (followText) followText.textContent = `Эту и все последующие (${followingCount} записей)`;
    const allText = document.getElementById("delSeriesAllText");
    if (allText) allText.textContent = `Всю серию целиком (${totalCount} записей)`;
    const singleRadio = document.querySelector('input[name="delSeriesChoice"][value="single"]');
    if (singleRadio) singleRadio.checked = true;
  }

  openModal("modalDelete");
}

async function confirmDeleteSession() {
  const id = state.focusedId;
  if (!id) return;

  const s = state.sessions.find(x => x.id === id);
  const choice = (s && s.series_id) ? (document.querySelector('input[name="delSeriesChoice"]:checked')?.value || "single") : "single";

  try {
    const query = (choice === "all" || choice === "series") ? "?scope=all&series=true" : (choice === "following" ? "?scope=following" : "?scope=single");
    await apiFetch(`/api/sessions/${id}${query}`, {
      method: "DELETE",
    });
    closeModal("modalDelete");
    state.focusedId = null;
    await refreshData();
  } catch (err) {
    showToast("Не удалось удалить запись: " + err.message, "error");
  }
}

// ----------------- DUPLICATE SESSION -----------------

async function duplicateFocusedSession() {
  if (!state.focusedId) return;
  try {
    const res = await apiFetch(`/api/sessions/${state.focusedId}/duplicate`, {
      method: "POST",
    });
    await refreshData();
    if (res.session && res.session.id) {
      setFocusedSession(res.session.id);
    }
  } catch (err) {
    showToast("Не удалось дублировать запись: " + err.message, "error");
  }
}

// ----------------- MULTI-CRITERIA FILTER MODAL -----------------

function openFilterModal() {
  // 1. Populate Types list in modal
  const typeList = document.getElementById("modalTypeList");
  if (typeList) {
    const allTypes = getAllAvailableTypes();
    const anyShown = state.selectedTypes === null || (state.selectedTypes.size > 0);
    const anyCounted = state.selectedStatsTypes === null || (state.selectedStatsTypes.size > 0);
    let html = `
      <div class="filter-row-col-headers" style="padding-bottom: 6px;">
        <span class="cb-icons-group">
          <span class="cb-icon header-cb ${anyShown ? '' : 'unchecked'}" 
                id="modalHeaderTypeShow"
                onclick="toggleAllModalTypesShow()" 
                title="Включить/выключить показ всех типов">${anyShown ? '[✓]' : '[ ]'}</span>
          <span class="cb-stats-icon header-cb ${anyCounted ? 'active' : 'unchecked'}" 
                id="modalHeaderTypeStats"
                onclick="toggleAllModalTypesStats()" 
                title="Включить/выключить учёт всех типов в статистике">${anyCounted ? '[#]' : '[ ]'}</span>
        </span>
        <span style="flex:1; padding-left: 2px;">Тип</span>
      </div>
    `;
    for (const t of allTypes) {
      const isChecked = isTypeSelected(t);
      const isCounted = isTypeCounted(t);
      let count = 0;
      if (t === "(без типа)") {
        count = state.sessions.filter(s => !s.type || s.type.trim() === "").length;
      } else {
        count = state.sessions.filter(s => s.type && s.type.toLowerCase() === t.toLowerCase()).length;
      }
      html += `
        <div class="type-filter-row ${isChecked ? '' : 'dimmed'}" data-name="${escapeHtml(t)}" onclick="toggleModalRow(this)">
          <span class="cb-icons-group">
            <span class="cb-icon ${isChecked ? '' : 'unchecked'}" 
                  onclick="event.stopPropagation(); toggleModalRowShown(this.closest('.type-filter-row'))" 
                  title="${isChecked ? 'Скрыть из ленты (клик)' : 'Показывать в ленте (клик)'}">${isChecked ? '[✓]' : '[ ]'}</span>
            <span class="cb-stats-icon ${isCounted ? 'active' : 'unchecked'}" 
                  onclick="event.stopPropagation(); toggleModalRowCounted(this.closest('.type-filter-row'))" 
                  title="${isCounted ? 'Исключить из статистики (клик)' : 'Учитывать в статистике (клик)'}">${isCounted ? '[#]' : '[ ]'}</span>
          </span>
          <span class="type-name" style="flex:1; min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; padding-left:2px;" 
                title="${escapeHtml(t)}">${escapeHtml(t)}</span>
          <span class="type-count-badge">${count} зап.</span>
        </div>
      `;
    }
    typeList.innerHTML = html;
  }

  // 2. Populate Statuses list in modal
  const statusList = document.getElementById("modalStatusList");
  if (statusList) {
    const allStatuses = getAllAvailableStatuses();
    const anyShown = state.selectedStatuses === null || (state.selectedStatuses.size > 0);
    const anyCounted = state.selectedStatsStatuses === null || (state.selectedStatsStatuses.size > 0);
    let html = `
      <div class="filter-row-col-headers" style="padding-bottom: 6px;">
        <span class="cb-icons-group">
          <span class="cb-icon header-cb ${anyShown ? '' : 'unchecked'}" 
                id="modalHeaderStatusShow"
                onclick="toggleAllModalStatusesShow()" 
                title="Включить/выключить показ всех статусов">${anyShown ? '[✓]' : '[ ]'}</span>
          <span class="cb-stats-icon header-cb ${anyCounted ? 'active' : 'unchecked'}" 
                id="modalHeaderStatusStats"
                onclick="toggleAllModalStatusesStats()" 
                title="Включить/выключить учёт всех статусов в статистике">${anyCounted ? '[#]' : '[ ]'}</span>
        </span>
        <span style="flex:1; padding-left: 2px;">Статус</span>
      </div>
    `;
    for (const st of allStatuses) {
      const isChecked = isStatusSelected(st);
      const isCounted = isStatusCounted(st);
      const customColor = sanitizeHexColor((state.statusColors && state.statusColors[st]) || '');
      let count = 0;
      if (st === "(без статуса)") {
        count = state.sessions.filter(s => !s.status || s.status.trim() === "").length;
      } else {
        count = state.sessions.filter(s => s.status && s.status.toLowerCase() === st.toLowerCase()).length;
      }

      const dotHtml = customColor ? `<span style="width:7px; height:7px; border-radius:50%; background:${customColor}; display:inline-block; margin-right:4px; flex-shrink:0;"></span>` : '';

      html += `
        <div class="type-filter-row ${isChecked ? '' : 'dimmed'}" data-name="${escapeHtml(st)}" onclick="toggleModalRow(this)">
          <span class="cb-icons-group">
            <span class="cb-icon ${isChecked ? '' : 'unchecked'}" 
                  onclick="event.stopPropagation(); toggleModalRowShown(this.closest('.type-filter-row'))" 
                  title="${isChecked ? 'Скрыть из ленты (клик)' : 'Показывать в ленте (клик)'}">${isChecked ? '[✓]' : '[ ]'}</span>
            <span class="cb-stats-icon ${isCounted ? 'active' : 'unchecked'}" 
                  onclick="event.stopPropagation(); toggleModalRowCounted(this.closest('.type-filter-row'))" 
                  title="${isCounted ? 'Исключить из статистики (клик)' : 'Учитывать в статистике (клик)'}">${isCounted ? '[#]' : '[ ]'}</span>
          </span>
          ${dotHtml}
          <span class="type-name" style="flex:1; min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; padding-left:2px;" 
                title="${escapeHtml(st)}">${escapeHtml(st)}</span>
          <span class="type-count-badge">${count} зап.</span>
        </div>
      `;
    }
    statusList.innerHTML = html;
  }

  // 3. Sync inputs and pills
  const minCashInp = document.getElementById("filterMinCashInput");
  const maxCashInp = document.getElementById("filterMaxCashInput");
  const minDurInp = document.getElementById("filterMinDurInput");
  const maxDurInp = document.getElementById("filterMaxDurInput");
  const timeFromInp = document.getElementById("filterTimeFromInput");
  const timeToInp = document.getElementById("filterTimeToInput");

  if (minCashInp) minCashInp.value = state.filterMinCash !== null ? state.filterMinCash : "";
  if (maxCashInp) maxCashInp.value = state.filterMaxCash !== null ? state.filterMaxCash : "";
  if (minDurInp) minDurInp.value = state.filterMinDur !== null ? state.filterMinDur : "";
  if (maxDurInp) maxDurInp.value = state.filterMaxDur !== null ? state.filterMaxDur : "";
  if (timeFromInp) timeFromInp.value = state.filterTimeFrom || "";
  if (timeToInp) timeToInp.value = state.filterTimeTo || "";

  document.querySelectorAll("#modalCashPills .filter-pill").forEach(btn => {
    btn.classList.toggle("active", (state.filterCash || "all") === btn.getAttribute("data-cash"));
  });
  document.querySelectorAll("#modalSeriesPills .filter-pill").forEach(btn => {
    btn.classList.toggle("active", (state.filterSeries || "all") === btn.getAttribute("data-series"));
  });

  updateFilterProfilesUI();
  switchFilterModalTab("types");
  openModal("modalFilter");
}

function openTypeModal() {
  openFilterModal();
}

function switchFilterModalTab(tab) {
  const tabs = ["types", "ranges", "advanced"];
  tabs.forEach(t => {
    const btn = document.getElementById("filterTabBtn" + t.charAt(0).toUpperCase() + t.slice(1));
    const panel = document.getElementById("filterTabPanel" + t.charAt(0).toUpperCase() + t.slice(1));
    if (btn) btn.classList.toggle("active", t === tab);
    if (panel) panel.style.display = t === tab ? "block" : "none";
  });
}

function toggleModalRow(row) {
  if (!row) return;
  const cb = row.querySelector(".cb-icon");
  const cbStats = row.querySelector(".cb-stats-icon");
  if (!cb || !cbStats) return;

  const isShown = !cb.classList.contains("unchecked");
  const isCounted = !cbStats.classList.contains("unchecked");

  if (isShown || isCounted) {
    row._prevState = { shown: isShown, counted: isCounted };
    cb.classList.add("unchecked");
    cb.textContent = "[ ]";
    cb.title = "Показывать в ленте (клик)";
    cbStats.classList.remove("active");
    cbStats.classList.add("unchecked");
    cbStats.textContent = "[ ]";
    cbStats.title = "Учитывать в статистике (клик)";
    row.classList.add("dimmed");
  } else {
    const prev = row._prevState || { shown: true, counted: true };
    if (prev.shown) {
      cb.classList.remove("unchecked");
      cb.textContent = "[✓]";
      cb.title = "Скрыть из ленты (клик)";
      row.classList.remove("dimmed");
    } else {
      cb.classList.add("unchecked");
      cb.textContent = "[ ]";
      cb.title = "Показывать в ленте (клик)";
    }
    if (prev.counted) {
      cbStats.classList.add("active");
      cbStats.classList.remove("unchecked");
      cbStats.textContent = "[#]";
      cbStats.title = "Исключить из статистики (клик)";
    } else {
      cbStats.classList.remove("active");
      cbStats.classList.add("unchecked");
      cbStats.textContent = "[ ]";
      cbStats.title = "Учитывать в статистике (клик)";
    }
    if (!prev.shown && !prev.counted) {
      row.classList.add("dimmed");
    }
  }
  updateModalHeaderButtons();
}

function toggleModalRowShown(row) {
  if (!row) return;
  const cb = row.querySelector(".cb-icon");
  if (!cb) return;
  const willBeActive = cb.classList.contains("unchecked");
  cb.classList.toggle("unchecked", !willBeActive);
  cb.textContent = willBeActive ? "[✓]" : "[ ]";
  cb.title = willBeActive ? "Скрыть из ленты (клик)" : "Показывать в ленте (клик)";
  row.classList.toggle("dimmed", !willBeActive);
  updateModalHeaderButtons();
}

function toggleModalRowCounted(row) {
  if (!row) return;
  const cbStats = row.querySelector(".cb-stats-icon");
  if (!cbStats) return;
  const willBeActive = cbStats.classList.contains("unchecked");
  cbStats.classList.toggle("active", willBeActive);
  cbStats.classList.toggle("unchecked", !willBeActive);
  cbStats.textContent = willBeActive ? "[#]" : "[ ]";
  cbStats.title = willBeActive ? "Исключить из статистики (клик)" : "Учитывать в статистике (клик)";
  updateModalHeaderButtons();
}

function toggleAllModalTypesShow() {
  const rows = document.querySelectorAll("#modalTypeList .type-filter-row");
  const anyShown = Array.from(rows).some(r => {
    const cb = r.querySelector(".cb-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  checkAllModalTypes(!anyShown);
  updateModalHeaderButtons();
}

function toggleAllModalTypesStats() {
  const rows = document.querySelectorAll("#modalTypeList .type-filter-row");
  const anyCounted = Array.from(rows).some(r => {
    const cb = r.querySelector(".cb-stats-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  checkAllModalTypesCounted(!anyCounted);
  updateModalHeaderButtons();
}

function toggleAllModalStatusesShow() {
  const rows = document.querySelectorAll("#modalStatusList .type-filter-row");
  const anyShown = Array.from(rows).some(r => {
    const cb = r.querySelector(".cb-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  checkAllModalStatuses(!anyShown);
  updateModalHeaderButtons();
}

function toggleAllModalStatusesStats() {
  const rows = document.querySelectorAll("#modalStatusList .type-filter-row");
  const anyCounted = Array.from(rows).some(r => {
    const cb = r.querySelector(".cb-stats-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  checkAllModalStatusesCounted(!anyCounted);
  updateModalHeaderButtons();
}

function updateModalHeaderButtons() {
  const typeRows = document.querySelectorAll("#modalTypeList .type-filter-row");
  const anyTypeShown = Array.from(typeRows).some(r => {
    const cb = r.querySelector(".cb-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  const anyTypeCounted = Array.from(typeRows).some(r => {
    const cb = r.querySelector(".cb-stats-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  const hTypeShow = document.getElementById("modalHeaderTypeShow");
  if (hTypeShow) {
    hTypeShow.classList.toggle("unchecked", !anyTypeShown);
    hTypeShow.textContent = anyTypeShown ? "[✓]" : "[ ]";
  }
  const hTypeStats = document.getElementById("modalHeaderTypeStats");
  if (hTypeStats) {
    hTypeStats.classList.toggle("active", anyTypeCounted);
    hTypeStats.classList.toggle("unchecked", !anyTypeCounted);
    hTypeStats.textContent = anyTypeCounted ? "[#]" : "[ ]";
  }

  const statusRows = document.querySelectorAll("#modalStatusList .type-filter-row");
  const anyStatusShown = Array.from(statusRows).some(r => {
    const cb = r.querySelector(".cb-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  const anyStatusCounted = Array.from(statusRows).some(r => {
    const cb = r.querySelector(".cb-stats-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  const hStatusShow = document.getElementById("modalHeaderStatusShow");
  if (hStatusShow) {
    hStatusShow.classList.toggle("unchecked", !anyStatusShown);
    hStatusShow.textContent = anyStatusShown ? "[✓]" : "[ ]";
  }
  const hStatusStats = document.getElementById("modalHeaderStatusStats");
  if (hStatusStats) {
    hStatusStats.classList.toggle("active", anyStatusCounted);
    hStatusStats.classList.toggle("unchecked", !anyStatusCounted);
    hStatusStats.textContent = anyStatusCounted ? "[#]" : "[ ]";
  }
}

function filterModalTypeList(query) {
  query = query.toLowerCase().trim();
  document.querySelectorAll("#modalTypeList .type-filter-row").forEach(row => {
    const txt = row.textContent.toLowerCase();
    row.style.display = txt.includes(query) ? "flex" : "none";
  });
}

function filterModalStatusList(query) {
  query = query.toLowerCase().trim();
  document.querySelectorAll("#modalStatusList .type-filter-row").forEach(row => {
    const txt = row.textContent.toLowerCase();
    row.style.display = txt.includes(query) ? "flex" : "none";
  });
}

function checkAllModalTypes(checkAll) {
  document.querySelectorAll("#modalTypeList .type-filter-row").forEach(row => {
    const cb = row.querySelector(".cb-icon");
    if (cb) {
      cb.textContent = checkAll ? "[✓]" : "[ ]";
      cb.classList.toggle("unchecked", !checkAll);
      row.classList.toggle("dimmed", !checkAll);
    }
  });
  updateModalHeaderButtons();
}

function checkAllModalStatuses(checkAll) {
  document.querySelectorAll("#modalStatusList .type-filter-row").forEach(row => {
    const cb = row.querySelector(".cb-icon");
    if (cb) {
      cb.textContent = checkAll ? "[✓]" : "[ ]";
      cb.classList.toggle("unchecked", !checkAll);
      row.classList.toggle("dimmed", !checkAll);
    }
  });
  updateModalHeaderButtons();
}

function checkAllModalTypesCounted(checkAll) {
  document.querySelectorAll("#modalTypeList .type-filter-row").forEach(row => {
    const cbStats = row.querySelector(".cb-stats-icon");
    if (cbStats) {
      cbStats.textContent = checkAll ? "[#]" : "[ ]";
      cbStats.classList.toggle("active", checkAll);
      cbStats.classList.toggle("unchecked", !checkAll);
    }
  });
  updateModalHeaderButtons();
}

function checkAllModalStatusesCounted(checkAll) {
  document.querySelectorAll("#modalStatusList .type-filter-row").forEach(row => {
    const cbStats = row.querySelector(".cb-stats-icon");
    if (cbStats) {
      cbStats.textContent = checkAll ? "[#]" : "[ ]";
      cbStats.classList.toggle("active", checkAll);
      cbStats.classList.toggle("unchecked", !checkAll);
    }
  });
  updateModalHeaderButtons();
}

function applyModalFilters() {
  // Apply Types Show / Count
  const allTypeRows = document.querySelectorAll("#modalTypeList .type-filter-row");
  const activeTypeRows = Array.from(allTypeRows).filter(r => {
    const cb = r.querySelector(".cb-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  if (activeTypeRows.length === allTypeRows.length) {
    state.selectedTypes = null; // all active -> no filter constraint
  } else if (activeTypeRows.length === 0) {
    state.selectedTypes = new Set(); // none active
  } else {
    state.selectedTypes = new Set();
    activeTypeRows.forEach(row => {
      const name = row.getAttribute("data-name");
      if (name) state.selectedTypes.add(name);
    });
  }

  const countedTypeRows = Array.from(allTypeRows).filter(r => {
    const cb = r.querySelector(".cb-stats-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  if (countedTypeRows.length === allTypeRows.length) {
    state.selectedStatsTypes = null;
  } else if (countedTypeRows.length === 0) {
    state.selectedStatsTypes = new Set();
  } else {
    state.selectedStatsTypes = new Set();
    countedTypeRows.forEach(row => {
      const name = row.getAttribute("data-name");
      if (name) state.selectedStatsTypes.add(name);
    });
  }

  // Apply Statuses Show / Count
  const allStatusRows = document.querySelectorAll("#modalStatusList .type-filter-row");
  const activeStatusRows = Array.from(allStatusRows).filter(r => {
    const cb = r.querySelector(".cb-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  if (activeStatusRows.length === allStatusRows.length) {
    state.selectedStatuses = null;
  } else if (activeStatusRows.length === 0) {
    state.selectedStatuses = new Set();
  } else {
    state.selectedStatuses = new Set();
    activeStatusRows.forEach(row => {
      const name = row.getAttribute("data-name");
      if (name) state.selectedStatuses.add(name);
    });
  }

  const countedStatusRows = Array.from(allStatusRows).filter(r => {
    const cb = r.querySelector(".cb-stats-icon");
    return cb && !cb.classList.contains("unchecked");
  });
  if (countedStatusRows.length === allStatusRows.length) {
    state.selectedStatsStatuses = null;
  } else if (countedStatusRows.length === 0) {
    state.selectedStatsStatuses = new Set();
  } else {
    state.selectedStatsStatuses = new Set();
    countedStatusRows.forEach(row => {
      const name = row.getAttribute("data-name");
      if (name) state.selectedStatsStatuses.add(name);
    });
  }

  // Apply inputs
  const minCashInp = document.getElementById("filterMinCashInput");
  const maxCashInp = document.getElementById("filterMaxCashInput");
  const minDurInp = document.getElementById("filterMinDurInput");
  const maxDurInp = document.getElementById("filterMaxDurInput");
  const timeFromInp = document.getElementById("filterTimeFromInput");
  const timeToInp = document.getElementById("filterTimeToInput");

  state.filterMinCash = minCashInp && minCashInp.value.trim() !== "" ? parseFloat(minCashInp.value) : null;
  state.filterMaxCash = maxCashInp && maxCashInp.value.trim() !== "" ? parseFloat(maxCashInp.value) : null;
  state.filterMinDur = minDurInp && minDurInp.value.trim() !== "" ? parseInt(minDurInp.value, 10) : null;
  state.filterMaxDur = maxDurInp && maxDurInp.value.trim() !== "" ? parseInt(maxDurInp.value, 10) : null;
  state.filterTimeFrom = timeFromInp ? timeFromInp.value.trim() : "";
  state.filterTimeTo = timeToInp ? timeToInp.value.trim() : "";

  closeModal("modalFilter");
  renderFiltersSidebar();
  refreshData();
}

// ----------------- SETTINGS MODAL & SERVICE -----------------

function switchSettingsTab(tab) {
  state.activeSettingsTab = tab;
  const globalBtn = document.getElementById("tabBtnGlobalSettings");
  const calBtn = document.getElementById("tabBtnCalendarSettings");
  const globalPanel = document.getElementById("tabPanelGlobalSettings");
  const calPanel = document.getElementById("tabPanelCalendarSettings");

  if (tab === "calendar") {
    if (globalBtn) globalBtn.classList.remove("active");
    if (calBtn) calBtn.classList.add("active");
    if (globalPanel) globalPanel.style.display = "none";
    if (calPanel) calPanel.style.display = "block";
    loadCalendarSettingsTab();
  } else {
    if (globalBtn) globalBtn.classList.add("active");
    if (calBtn) calBtn.classList.remove("active");
    if (globalPanel) globalPanel.style.display = "block";
    if (calPanel) calPanel.style.display = "none";
  }
}

function loadCalendarSettingsTab() {
  const calKey = (state.config && state.config.active_calendar) ? state.config.active_calendar : "";
  const calLabel = calKey ? calKey : "Основной (mycal)";
  const titleSpan = document.getElementById("settingsCalName");
  if (titleSpan) titleSpan.textContent = calLabel;

  const fields = [
    { id: "calFieldDate", key: "date" },
    { id: "calFieldTime", key: "time" },
    { id: "calFieldName", key: "name" },
    { id: "calFieldType", key: "type" },
    { id: "calFieldDuration", key: "duration" },
    { id: "calFieldStatus", key: "status" },
    { id: "calFieldCash", key: "cash" },
    { id: "calFieldNotes", key: "notes" },
  ];
  for (const f of fields) {
    const el = document.getElementById(f.id);
    if (el) el.checked = isFieldVisible(f.key);
  }

  const calTheme = document.getElementById("calThemeOverride");
  if (calTheme) {
    calTheme.value = (state.calendarSettings && state.calendarSettings.theme) ? state.calendarSettings.theme : "";
  }

  const calDur = document.getElementById("calDurationOverride");
  if (calDur) {
    if (state.calendarSettings && state.calendarSettings.default_duration !== undefined && state.calendarSettings.default_duration !== null) {
      calDur.value = String(state.calendarSettings.default_duration);
    } else {
      calDur.value = "";
    }
  }

  const calType = document.getElementById("calTypeOverride");
  if (calType) {
    const curVal = (state.calendarSettings && state.calendarSettings.default_type) ? state.calendarSettings.default_type : "";
    calType.innerHTML = '<option value="">(Наследовать из общих настроек)</option>';
    (state.types || []).forEach(t => {
      const opt = document.createElement("option");
      opt.value = t;
      opt.textContent = t;
      calType.appendChild(opt);
    });
    calType.value = curVal;
  }
}

function onCalendarFieldCheckChange() {
  const nameBox = document.getElementById("calFieldName");
  const notesBox = document.getElementById("calFieldNotes");
  if (nameBox && notesBox && !nameBox.checked && !notesBox.checked) {
    showToast("Хотя бы одно из полей «Наименование» или «Заметка» должно оставаться включённым!", "warning");
    nameBox.checked = true;
  }
}

function previewCalTheme(theme) {
  if (theme) {
    changeTheme(theme, true);
  } else {
    const eff = getEffectiveConfig();
    const fallback = eff.theme || state.config.theme || "tokyo";
    changeTheme(fallback, true);
  }
}

async function saveCalendarSettings() {
  const fieldOrder = [
    { id: "calFieldDate", val: "Дата" },
    { id: "calFieldTime", val: "Время" },
    { id: "calFieldName", val: "Наименование" },
    { id: "calFieldType", val: "Категория" },
    { id: "calFieldDuration", val: "Длительность" },
    { id: "calFieldStatus", val: "Статус" },
    { id: "calFieldCash", val: "Кэш" },
    { id: "calFieldNotes", val: "Заметка" },
  ];
  const checkedFields = [];
  for (const item of fieldOrder) {
    const cb = document.getElementById(item.id);
    if (cb && cb.checked) {
      checkedFields.push(item.val);
    }
  }
  if (checkedFields.length === 0) {
    showToast("Необходимо выбрать хотя бы одно поле", "warning");
    return;
  }
  const visible_fields = checkedFields.join("; ");
  const themeVal = document.getElementById("calThemeOverride")?.value || "";
  const durVal = document.getElementById("calDurationOverride")?.value;
  const typeVal = document.getElementById("calTypeOverride")?.value || "";

  const payload = {
    visible_fields: visible_fields,
    theme: themeVal ? themeVal : null,
    default_duration: (durVal !== "" && durVal !== undefined && durVal !== null) ? parseInt(durVal, 10) : null,
    default_type: typeVal ? typeVal : null,
  };

  try {
    const res = await apiFetch("/api/calendars/settings", {
      method: "POST",
      body: JSON.stringify(payload),
    });
    if (res.effective_config) {
      state.effectiveConfig = res.effective_config;
      state.calendarSettings = res.settings;
      const effTheme = state.effectiveConfig.theme || state.config.theme;
      if (effTheme) changeTheme(effTheme, true);
    }
    closeModal("modalSettings");
    updateFeedGridTemplate();
    updateSortHeadersUI();
    renderFeed();
    if (state.focusedId) {
      const s = state.sessions.find(x => x.id === state.focusedId);
      renderInspector(s);
    }
    showToast("Настройки календаря успешно сохранены!", "success");
  } catch (err) {
    showToast("Ошибка сохранения настроек календаря: " + err.message, "error");
  }
}

async function resetCalendarSettings() {
  const ok = await openConfirmModal({
    title: "Сброс настроек календаря",
    message: "Сбросить все персональные настройки текущего календаря к общим?",
    confirmLabel: "Сбросить",
    danger: true,
  });
  if (!ok) return;
  try {
    const res = await apiFetch("/api/calendars/settings", {
      method: "POST",
      body: JSON.stringify({ reset: true }),
    });
    if (res.effective_config) {
      state.effectiveConfig = res.effective_config;
      state.calendarSettings = null;
      const effTheme = state.effectiveConfig.theme || state.config.theme;
      if (effTheme) changeTheme(effTheme, true);
    }
    loadCalendarSettingsTab();
    updateFeedGridTemplate();
    updateSortHeadersUI();
    renderFeed();
    if (state.focusedId) {
      const s = state.sessions.find(x => x.id === state.focusedId);
      renderInspector(s);
    }
    showToast("Настройки календаря сброшены к общим!", "success");
  } catch (err) {
    showToast("Ошибка сброса настроек календаря: " + err.message, "error");
  }
}

async function runDataDoctorCheck() {
  const out = document.getElementById("dataDoctorResult");
  if (out) out.textContent = "Проверка базы данных...";
  try {
    const res = await apiFetch("/api/repair");
    const count = res.count || 0;
    if (count === 0) {
      if (out) out.innerHTML = '<span style="color: var(--accent-green);">✓ Проблем в данных не обнаружено.</span>';
      showToast("Data Doctor: проблем не обнаружено", "success");
    } else {
      const items = (res.issues || []).slice(0, 6).map(i => `• [${escapeHtml(i.ID || "—")}] ${escapeHtml(i.Detail || "")}`).join("<br>");
      if (out) {
        out.innerHTML = `<div style="color: var(--accent-orange); font-weight: 600;">⚠ Найдено проблем: ${count}</div><div style="margin-top:4px;">${items}</div>`;
      }
      showToast(`Data Doctor обнаружил проблем: ${count}`, "warning");
    }
  } catch (err) {
    if (out) out.textContent = "Ошибка проверки: " + err.message;
    showToast("Ошибка проверки данных: " + err.message, "error");
  }
}

async function runDataDoctorRepair() {
  const ok = await openConfirmModal({
    title: "Data Doctor — починка данных",
    message: "Исправить дубликаты ID, обнулить отрицательную длительность, нормализовать время и удалить записи с нечитаемыми ID?",
    confirmLabel: "Выполнить починку",
    danger: false,
  });
  if (!ok) return;
  const out = document.getElementById("dataDoctorResult");
  try {
    const res = await apiFetch("/api/repair", { method: "POST" });
    const fixed = res.fixed || 0;
    if (fixed === 0) {
      if (out) out.innerHTML = '<span style="color: var(--accent-green);">✓ База уже в порядке, исправлений не требуется.</span>';
      showToast("Data Doctor: исправлений не требуется", "success");
    } else {
      if (out) out.innerHTML = `<span style="color: var(--accent-green);">✓ Исправлено/удалено записей: ${fixed}</span>`;
      showToast(`Data Doctor: исправлено записей — ${fixed}`, "success");
      await refreshData();
    }
  } catch (err) {
    showToast("Ошибка починки данных: " + err.message, "error");
  }
}

function openSettingsModal() {
  switchSettingsTab("global");
  fetchServiceStatus();
  renderSettingsManageLists();
  if (document.getElementById("cfgDurationUnit")) {
    document.getElementById("cfgDurationUnit").value = state.config.duration_unit || "min";
  }
  if (document.getElementById("cfgDefaultType")) {
    const select = document.getElementById("cfgDefaultType");
    const currentVal = state.config.default_type || "";
    select.innerHTML = '<option value="">(Автоматически / первая доступная)</option>';
    (state.types || []).forEach(t => {
      const opt = document.createElement("option");
      opt.value = t;
      opt.textContent = t;
      select.appendChild(opt);
    });
    select.value = currentVal;
  }
  if (document.getElementById("cfgSplitMode")) {
    document.getElementById("cfgSplitMode").value = state.activeSplitMode || state.config.split_mode || "none";
  }
  if (document.getElementById("cfgSilentAddNames")) {
    document.getElementById("cfgSilentAddNames").value = state.config.silent_add_names ? "true" : "false";
  }
  if (document.getElementById("cfgUseSystemDate")) {
    document.getElementById("cfgUseSystemDate").value = state.config.use_system_date !== false ? "true" : "false";
  }
  if (document.getElementById("cfgCustomDate")) {
    document.getElementById("cfgCustomDate").value = state.config.custom_date || toISODate(new Date());
  }
  if (document.getElementById("cfgDataPath")) {
    document.getElementById("cfgDataPath").value = state.config.data_path || "";
  }
  if (document.getElementById("cfgTUIDefaultPeriod")) {
    document.getElementById("cfgTUIDefaultPeriod").value = state.config.tui_default_period || "today";
  }
  if (document.getElementById("cfgTheme")) {
    document.getElementById("cfgTheme").value = state.config.theme || localStorage.getItem("mycal_theme") || "tokyo";
  }
  if (document.getElementById("cfgWebLAN")) {
    document.getElementById("cfgWebLAN").value = state.config.web_lan ? "true" : "false";
  }
  if (document.getElementById("cfgLanguage")) {
    const langSelect = document.getElementById("cfgLanguage");
    langSelect.innerHTML = "";
    const available = Array.isArray(state.languages) && state.languages.length > 0 ? state.languages : [
      {code: "ru", name: "Русский"},
      {code: "en", name: "English"}
    ];
    available.forEach(l => {
      const opt = document.createElement("option");
      opt.value = l.code;
      opt.textContent = `[${l.code}] ${l.name}` + (l.is_custom ? " (внешний)" : "");
      langSelect.appendChild(opt);
    });
    langSelect.value = state.config.language || state.currentLanguage || "ru";
  }
  if (document.getElementById("cfgLocalePath")) {
    document.getElementById("cfgLocalePath").value = state.config.locale_path || "";
  }
  updateLANUrlsHint();
  applySettingModesVisibility();
  openModal("modalSettings");
}

function updateLANUrlsHint() {
  const hintEl = document.getElementById("lanUrlsHint");
  if (!hintEl) return;
  const isLAN = document.getElementById("cfgWebLAN")?.value === "true";
  const port = parseInt(document.getElementById("cfgWebPort")?.value || state.config.web_port || 8080, 10) || 8080;
  if (!isLAN) {
    hintEl.innerHTML = `Локальный адрес: <strong>http://127.0.0.1:${port}</strong> (или запустите <code>mycal web --lan</code>)`;
    return;
  }
  const ips = Array.isArray(state.lanIPs) && state.lanIPs.length > 0 ? state.lanIPs : ["<IP-этого-ПК>"];
  const links = ips.map(ip => `<strong>http://${escapeHtml(ip)}:${port}</strong>`).join(", ");
  hintEl.innerHTML = `Адрес для других устройств в сети: ${links} <span style="color: var(--text-dim);">(вступает в силу при следующем запуске сервера или перезапуске службы)</span>`;
}

function isSettingEnabledForWeb(key) {
  const modes = state.config && state.config.setting_modes && state.config.setting_modes[key];
  if (!Array.isArray(modes) || modes.length === 0) return true;
  return modes.includes("web");
}

function toggleCustomDateInput() {
  const group = document.getElementById("cfgCustomDateGroup");
  const select = document.getElementById("cfgUseSystemDate");
  if (!group || !select) return;
  const enabledForWeb = isSettingEnabledForWeb("custom_date");
  group.style.display = (enabledForWeb && select.value === "false") ? "block" : "none";
}

function applySettingModesVisibility() {
  document.querySelectorAll("#modalSettings [data-setting-key]").forEach(el => {
    const key = el.getAttribute("data-setting-key");
    if (key === "custom_date") {
      toggleCustomDateInput();
      return;
    }
    el.style.display = isSettingEnabledForWeb(key) ? "block" : "none";
  });
}

async function saveSettings() {
  if (state.activeSettingsTab === "calendar") {
    await saveCalendarSettings();
    return;
  }
  const default_mode = document.getElementById("cfgDefaultMode") ? document.getElementById("cfgDefaultMode").value : "cli";
  const web_port = (document.getElementById("cfgWebPort") ? parseInt(document.getElementById("cfgWebPort").value, 10) : 8080) || 8080;
  const web_lan = document.getElementById("cfgWebLAN") ? (document.getElementById("cfgWebLAN").value === "true") : !!state.config.web_lan;
  const default_duration = parseInt(document.getElementById("cfgDefaultDuration").value, 10) || 60;
  const duration_unit = document.getElementById("cfgDurationUnit") ? document.getElementById("cfgDurationUnit").value : "min";
  const default_type = document.getElementById("cfgDefaultType") ? document.getElementById("cfgDefaultType").value : "";
  const date_check_mode = document.getElementById("cfgDateCheckMode").value;
  const ask_on_conflict = document.getElementById("cfgAskConflict").value === "true";
  const silent_add_names = document.getElementById("cfgSilentAddNames") ? (document.getElementById("cfgSilentAddNames").value === "true") : false;
  const split_mode = document.getElementById("cfgSplitMode") ? document.getElementById("cfgSplitMode").value : "none";
  const use_system_date = document.getElementById("cfgUseSystemDate") ? (document.getElementById("cfgUseSystemDate").value === "true") : true;
  const custom_date = document.getElementById("cfgCustomDate") ? document.getElementById("cfgCustomDate").value.trim() : (state.config.custom_date || "");
  const data_path = document.getElementById("cfgDataPath") ? document.getElementById("cfgDataPath").value.trim() : "";
  const tui_default_period = document.getElementById("cfgTUIDefaultPeriod") ? document.getElementById("cfgTUIDefaultPeriod").value : "today";
  const theme = document.getElementById("cfgTheme") ? document.getElementById("cfgTheme").value : (localStorage.getItem("mycal_theme") || "tokyo");
  const language = document.getElementById("cfgLanguage") ? document.getElementById("cfgLanguage").value : (state.config.language || "ru");
  const locale_path = document.getElementById("cfgLocalePath") ? document.getElementById("cfgLocalePath").value.trim() : (state.config.locale_path || "");

  try {
    const updated = {
      ...state.config,
      default_mode,
      web_port,
      web_lan,
      theme,
      language,
      locale_path,
      default_duration,
      duration_unit,
      default_type,
      date_check_mode,
      ask_on_conflict,
      silent_add_names,
      split_mode,
      use_system_date,
      custom_date,
      data_path,
      tui_default_period,
    };
    await apiFetch("/api/config", {
      method: "POST",
      body: JSON.stringify(updated),
    });
    await fetchLocale(language);
    await fetchConfig();
    await refreshData();
    closeModal("modalSettings");
    renderFeed();
    showToast("Настройки успешно сохранены!", "success");
  } catch (err) {
    showToast("Ошибка сохранения настроек: " + err.message, "error");
  }
}

async function fetchServiceStatus() {
  const badge = document.getElementById("serviceStatusBadge");
  const btnInstall = document.getElementById("btnServiceInstall");
  const btnRestart = document.getElementById("btnServiceRestart");
  const btnStop = document.getElementById("btnServiceStop");
  const btnUninstall = document.getElementById("btnServiceUninstall");
  const detailsBox = document.getElementById("serviceDetailsBox");

  if (!badge) return;
  badge.textContent = "Проверка...";
  badge.className = "badge-pill stat-blue";

  try {
    const info = await apiFetch("/api/service/status");
    if (info.running) {
      badge.textContent = "● Служба активна (работает)";
      badge.className = "badge-pill stat-green";
      btnInstall.style.display = "none";
      btnRestart.style.display = "inline-block";
      btnStop.style.display = "inline-block";
      btnUninstall.style.display = "inline-block";
    } else if (info.installed) {
      badge.textContent = "○ Служба остановлена";
      badge.className = "badge-pill stat-yellow";
      btnInstall.textContent = "Запустить службу";
      btnInstall.style.display = "inline-block";
      btnRestart.style.display = "none";
      btnStop.style.display = "none";
      btnUninstall.style.display = "inline-block";
    } else {
      badge.textContent = "✕ Служба не установлена";
      badge.className = "badge-pill";
      btnInstall.textContent = "Установить и запустить службу";
      btnInstall.style.display = "inline-block";
      btnRestart.style.display = "none";
      btnStop.style.display = "none";
      btnUninstall.style.display = "none";
    }

    if (info.details) {
      detailsBox.style.display = "block";
      detailsBox.textContent = info.platform + (info.unit_path ? "\nЮнит: " + info.unit_path : "") + "\n\n" + info.details;
    } else {
      detailsBox.style.display = "none";
    }
  } catch (err) {
    badge.textContent = "Ошибка получения статуса";
    badge.className = "badge-pill stat-red";
  }
}

async function serviceAction(action) {
  const port = parseInt(document.getElementById("cfgWebPort").value, 10) || 8080;
  try {
    const res = await apiFetch("/api/service/action", {
      method: "POST",
      body: JSON.stringify({ action, port }),
    });
    if (res.ok) {
      showToast("Команда службы выполнена успешно!", "success");
      await fetchServiceStatus();
    } else {
      showToast("Ошибка: " + (res.error || "Неизвестная ошибка"), "error");
    }
  } catch (err) {
    showToast("Ошибка службы: " + err.message, "error");
  }
}

// ----------------- THEME & RESPONSIVE TABS -----------------

let themePersistTimer = null;
function persistThemeConfig(theme) {
  if (themePersistTimer) clearTimeout(themePersistTimer);
  themePersistTimer = setTimeout(async () => {
    if (!state.config) return;
    try {
      await apiFetch("/api/config", {
        method: "POST",
        body: JSON.stringify({ ...state.config, theme }),
      });
    } catch (_) {}
  }, 400);
}

function changeTheme(theme, skipPersist = false) {
  if (theme === "tokyo") {
    document.documentElement.removeAttribute("data-theme");
  } else {
    document.documentElement.setAttribute("data-theme", theme);
  }
  localStorage.setItem("mycal_theme", theme);
  const themeSelect = document.getElementById("themeSelect");
  if (themeSelect && themeSelect.value !== theme) {
    themeSelect.value = theme;
  }
  const cfgTheme = document.getElementById("cfgTheme");
  if (cfgTheme && cfgTheme.value !== theme) {
    cfgTheme.value = theme;
  }
  if (!skipPersist && state.config) {
    state.config.theme = theme;
    persistThemeConfig(theme);
  }
}

function switchMobileTab(tab) {
  state.mobileTab = tab;
  document.getElementById("mainWorkspace").setAttribute("data-mobile-tab", tab);
  document.querySelectorAll(".mobile-nav-btn").forEach(btn => {
    btn.classList.toggle("active", btn.dataset.tab === tab);
  });
  window.scrollTo({ top: 0, behavior: "instant" });
}

// ======================== KEYBOARD NAVIGATION ========================

function initGlobalKeyboard() {
  window.addEventListener("keydown", (e) => {
    // If inside a text input / textarea, only allow Escape
    if (["INPUT", "TEXTAREA", "SELECT"].includes(document.activeElement.tagName)) {
      if (e.key === "Escape") {
        document.activeElement.blur();
        hideStatusPopup();
        hideContextMenu();
      }
      return;
    }

    // Modal open -> let Esc close it
    if (document.querySelector("dialog[open]")) {
      return;
    }

    if (e.key === "Escape") {
      const ctxMenu = document.getElementById("rowContextMenu");
      const statusPopup = document.getElementById("statusPickerPopup");
      const ctxOpen = ctxMenu && ctxMenu.style.display !== "none" && ctxMenu.style.display !== "";
      const statusOpen = statusPopup && statusPopup.style.display !== "none" && statusPopup.style.display !== "";
      if (ctxOpen || statusOpen) {
        e.preventDefault();
        hideStatusPopup();
        hideContextMenu();
        return;
      }
      if (getActiveFiltersCount() > 0) {
        e.preventDefault();
        clearAllFilters();
        return;
      }
    }

    if ((e.ctrlKey || e.metaKey) && !e.altKey && (e.key === "z" || e.key === "Z" || e.key === "я" || e.key === "Я")) {
      e.preventDefault();
      undoLastAction();
      return;
    }

    // Never hijack browser shortcuts like Ctrl+C, Ctrl+D, Ctrl+F, Ctrl+A, Ctrl+S, Ctrl+X
    if (e.ctrlKey || e.metaKey || e.altKey) {
      return;
    }

    switch (e.key) {
      case "ArrowDown":
      case "j":
        e.preventDefault();
        moveFocusedSession(1);
        break;
      case "ArrowUp":
      case "k":
        e.preventDefault();
        moveFocusedSession(-1);
        break;
      case "a":
      case "ф":
        e.preventDefault();
        openAddModal();
        break;
      case "e":
      case "е":
      case "\\":
        e.preventDefault();
        editFocusedSession();
        break;
      case "C":
      case "С":
        if (state.focusedId) {
          e.preventDefault();
          openSessionColorPicker(state.focusedId);
        }
        break;
      case "c":
      case "с":
        e.preventDefault();
        duplicateFocusedSession();
        break;
      case "v":
      case "м":
        e.preventDefault();
        cycleFocusedSessionStatus();
        break;
      case "m":
      case "ь":
        e.preventDefault();
        openMoveFocusedSessionModal();
        break;
      case "u":
      case "г":
      case "#":
        if (state.focusedId) {
          e.preventDefault();
          toggleSessionNoStats(state.focusedId);
        }
        break;
      case "z":
      case "я":
        e.preventDefault();
        undoLastAction();
        break;
      case "x":
      case "ч":
        e.preventDefault();
        exportCurrentSessionsCSV();
        break;
      case "X":
      case "Ч":
        e.preventDefault();
        triggerImportFile();
        break;
      case "d":
      case "в":
        e.preventDefault();
        deleteFocusedSession();
        break;
      case "t":
      case "т":
      case "f":
      case "а":
        e.preventDefault();
        openFilterModal();
        break;
      case "/":
        e.preventDefault();
        const inp = document.getElementById("topSearchInput");
        inp.focus();
        inp.select();
        break;
      case "s":
      case "ы":
        e.preventDefault();
        openSettingsModal();
        break;
    }
  });
}

function moveFocusedSession(dir) {
  if (state.sessions.length === 0) return;
  const curIdx = state.sessions.findIndex(s => s.id === state.focusedId);
  let nextIdx = curIdx + dir;
  if (nextIdx < 0) nextIdx = 0;
  if (nextIdx >= state.sessions.length) nextIdx = state.sessions.length - 1;

  const nextId = state.sessions[nextIdx].id;
  setFocusedSession(nextId);

  const row = document.querySelector(`.session-row[data-id="${nextId}"]`);
  if (row) row.scrollIntoView({ block: "nearest" });
}

// ======================== UTILITIES ========================

function getEffectiveDate() {
  if (state.config && state.config.use_system_date === false && state.config.custom_date && /^\d{4}-\d{2}-\d{2}$/.test(state.config.custom_date)) {
    const d = new Date(state.config.custom_date + "T12:00:00");
    if (!isNaN(d.getTime())) return d;
  }
  return new Date();
}

function toISODate(d) {
  if (!d) return "";
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

function getWeekBounds(refDate = new Date()) {
  const d = new Date(refDate);
  const day = (d.getDay() + 6) % 7; // 0 = Mon, 6 = Sun
  const monday = new Date(d);
  monday.setDate(d.getDate() - day);
  monday.setHours(0, 0, 0, 0);
  const sunday = new Date(monday);
  sunday.setDate(monday.getDate() + 6);
  sunday.setHours(23, 59, 59, 999);
  return { monday, sunday };
}

function getMonthBounds(year, month) {
  const first = new Date(year, month, 1);
  const last = new Date(year, month + 1, 0);
  return { first, last };
}

function getISOWeekNumber(d) {
  const date = new Date(Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()));
  const dayNum = date.getUTCDay() || 7;
  date.setUTCDate(date.getUTCDate() + 4 - dayNum);
  const yearStart = new Date(Date.UTC(date.getUTCFullYear(), 0, 1));
  return Math.ceil((((date - yearStart) / 86400000) + 1) / 7);
}

function formatShortDate(iso) {
  if (!iso || iso.length < 10) return iso;
  const parts = iso.split("-");
  return `${parts[2]}.${parts[1]}`;
}

function getWeekdayShort(iso) {
  if (!iso) return "";
  const d = new Date(iso + "T00:00:00");
  const days = ["Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"];
  return days[d.getDay()];
}

function sessionDate(s) {
  if (s.id && s.id.length >= 8) {
    return `${s.id.slice(0,4)}-${s.id.slice(4,6)}-${s.id.slice(6,8)}`;
  }
  return new Date().toISOString().slice(0, 10);
}

function formatISODate(iso) {
  if (!iso || iso.length < 10) return iso;
  const parts = iso.split("-");
  return `${parts[2]}.${parts[1]}.${parts[0]}`;
}

function formatDateHeader(iso) {
  if (!iso || iso.length < 10) return iso;
  const d = new Date(iso + "T00:00:00");
  const weekdays = ["Воскресенье", "Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота"];
  const dayName = weekdays[d.getDay()];

  const today = new Date().toISOString().slice(0, 10);
  const isToday = iso === today;

  return `${formatISODate(iso)}, ${dayName} ${isToday ? '(Сегодня)' : ''}`;
}

function getStatusClass(status) {
  if (!status) return "status-empty";
  const s = status.toLowerCase();
  if (s.includes("актив") || s.includes("выполн")) return "status-active";
  if (s.includes("пропущ")) return "status-skip";
  if (s.includes("отмен")) return "status-cancel";
  return "status-active";
}

function escapeHtml(str) {
  if (!str) return "";
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#039;");
}

function debounce(fn, wait) {
  let timer;
  return function (...args) {
    clearTimeout(timer);
    timer = setTimeout(() => fn.apply(this, args), wait);
  };
}

function parseCash(val) {
  if (val === undefined || val === null || val === "") return 0.0;
  if (typeof val === "number") return isNaN(val) ? 0.0 : val;
  const s = String(val).replace(",", ".").trim();
  const num = parseFloat(s);
  return isNaN(num) ? 0.0 : Math.round(num * 100) / 100;
}

function parseStrictCash(val) {
  if (val === undefined || val === null) return 0.0;
  const s = String(val).replace(",", ".").trim();
  if (s === "") return 0.0;
  if (!/^[+-]?(\d+(\.\d*)?|\.\d+)$/.test(s)) return null;
  const num = Number(s);
  if (!Number.isFinite(num)) return null;
  return Math.round(num * 100) / 100;
}

function parseStrictDuration(val) {
  if (val === undefined || val === null) return null;
  const s = String(val).trim();
  if (s === "") return null;
  if (!/^\d+$/.test(s)) return null;
  const num = parseInt(s, 10);
  if (!Number.isFinite(num) || num < 0 || num > 10080) return null;
  return num;
}

function formatCash(val) {
  const n = parseCash(val);
  return n.toLocaleString("ru-RU", { minimumFractionDigits: 1, maximumFractionDigits: 2 });
}

// ======================== MULTI-CALENDAR MANAGEMENT ========================

function renderCalendarSelect() {
  const select = document.getElementById("calendarSelect");
  if (!select) return;
  const splitNames = {
    none: "1 файл",
    year: "по годам",
    month: "по месяцам",
  };
  const cals = Array.isArray(state.calendars) && state.calendars.length > 0
    ? state.calendars
    : [{ key: "", label: "Основной (mycal)", split_mode: "none", active: true }];

  select.innerHTML = "";
  let activeKey = (state.config && state.config.active_calendar) ? state.config.active_calendar : "";
  for (const c of cals) {
    const opt = document.createElement("option");
    opt.value = c.key;
    const modeTag = splitNames[c.split_mode] || "1 файл";
    opt.textContent = `🗂️ ${c.label} [${modeTag}]`;
    if (c.active) {
      activeKey = c.key;
    }
    select.appendChild(opt);
  }
  const createOpt = document.createElement("option");
  createOpt.value = "__create__";
  createOpt.textContent = "➕ Создать календарь записей...";
  select.appendChild(createOpt);

  select.value = activeKey;
}

async function onCalendarSelectChange(val) {
  if (val === "__create__") {
    renderCalendarSelect();
    openCreateCalendarModal();
    return;
  }
  try {
    const res = await apiFetch("/api/calendars", {
      method: "POST",
      body: JSON.stringify({ action: "select", key: val }),
    });
    if (res.config) state.config = res.config;
    if (res.effective_config) {
      state.effectiveConfig = res.effective_config;
      state.calendarSettings = res.calendar_settings || null;
      const effTheme = state.effectiveConfig.theme || state.config.theme;
      if (effTheme) changeTheme(effTheme, true);
    }
    if (Array.isArray(res.calendars)) state.calendars = res.calendars;
    state.activeSplitMode = res.active_split_mode || "none";
    renderCalendarSelect();
    updateFeedGridTemplate();
    updateSortHeadersUI();
    await Promise.all([fetchTypes(), fetchStatuses()]);
    await refreshData();
  } catch (err) {
    showToast("Не удалось переключить календарь: " + err.message, "error");
    renderCalendarSelect();
  }
}

function openCreateCalendarModal() {
  const inp = document.getElementById("newCalPrefix");
  const modeSel = document.getElementById("newCalSplitMode");
  if (inp) inp.value = "";
  if (modeSel) modeSel.value = "none";
  updateNewCalPreview();
  openModal("modalCreateCalendar");
  if (inp) setTimeout(() => inp.focus(), 50);
}

function updateNewCalPreview() {
  const inp = document.getElementById("newCalPrefix");
  const modeSel = document.getElementById("newCalSplitMode");
  const preview = document.getElementById("newCalFilePreview");
  if (!preview) return;
  const base = (state.config && state.config.data_file_name) ? state.config.data_file_name : "mycal";
  const raw = inp ? inp.value.trim().replace(/--+/g, "-") : "";
  const prefix = raw || "префикс";
  const mode = modeSel ? modeSel.value : "none";
  const year = new Date().getFullYear();
  const month = String(new Date().getMonth() + 1).padStart(2, "0");
  let fileName = `${base}--${prefix}.json`;
  if (mode === "year") {
    fileName = `${year}_${base}--${prefix}.json`;
  } else if (mode === "month") {
    fileName = `${year}-${month}_${base}--${prefix}.json`;
  }
  preview.innerHTML = `Файл на диске: <code>${escapeHtml(fileName)}</code>`;
}

async function handleCreateCalendarSubmit(e) {
  if (e && typeof e.preventDefault === "function") e.preventDefault();
  const inp = document.getElementById("newCalPrefix");
  const modeSel = document.getElementById("newCalSplitMode");
  const key = inp ? inp.value.trim() : "";
  const split_mode = modeSel ? modeSel.value : "none";
  if (!key) {
    showToast("Введите префикс календаря", "warning");
    return;
  }
  try {
    const res = await apiFetch("/api/calendars", {
      method: "POST",
      body: JSON.stringify({ action: "create", key, split_mode }),
    });
    if (res.config) state.config = res.config;
    if (res.effective_config) {
      state.effectiveConfig = res.effective_config;
      state.calendarSettings = res.calendar_settings || null;
      const effTheme = state.effectiveConfig.theme || state.config.theme;
      if (effTheme) changeTheme(effTheme, true);
    }
    if (Array.isArray(res.calendars)) state.calendars = res.calendars;
    state.activeSplitMode = res.active_split_mode || split_mode;
    closeModal("modalCreateCalendar");
    renderCalendarSelect();
    updateFeedGridTemplate();
    updateSortHeadersUI();
    await Promise.all([fetchTypes(), fetchStatuses()]);
    await refreshData();
  } catch (err) {
    showToast("Не удалось создать календарь: " + err.message, "error");
  }
}

// ======================== QUICK STATUS CYCLE (v), UNDO (u), MOVE (m), IMPORT/EXPORT ========================

async function cycleFocusedSessionStatus() {
  const statuses = (state.statuses && state.statuses.length > 0)
    ? state.statuses
    : ["Активно", "Завершено", "В процессе", "Запланировано", "Пропущено", "Отменено"];
  const cycle = [...statuses.filter(st => st && st !== "~пусто~"), ""];

  if (state.selectedBatchIds && state.selectedBatchIds.size > 0) {
    const ids = Array.from(state.selectedBatchIds);
    const firstSess = state.sessions.find(s => s.id === ids[0]);
    const cur = (firstSess && firstSess.status) ? firstSess.status : "";
    const idx = cycle.indexOf(cur);
    const nextStatus = cycle[(idx + 1) % cycle.length];
    try {
      await apiFetch("/api/sessions/batch", {
        method: "PATCH",
        body: JSON.stringify({ ids, field: "status", value: nextStatus }),
      });
      await refreshData();
    } catch (err) {
      showToast("Не удалось сменить статус: " + err.message, "error");
    }
    return;
  }

  if (!state.focusedId) return;
  const s = state.sessions.find(x => x.id === state.focusedId);
  if (!s) return;

  const cur = s.status || "";
  const idx = cycle.indexOf(cur);
  const nextStatus = cycle[(idx + 1) % cycle.length];

  try {
    await apiFetch(`/api/sessions/${s.id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status: nextStatus }),
    });
    await refreshData();
  } catch (err) {
    showToast("Не удалось сменить статус: " + err.message, "error");
  }
}

async function undoLastAction() {
  try {
    const res = await apiFetch("/api/undo", {
      method: "POST",
      body: JSON.stringify({}),
    });
    if (res && res.ok) {
      await Promise.all([fetchTypes(), fetchStatuses()]);
      await refreshData();
    }
  } catch (err) {
    showToast("Отмена действия: " + err.message, "warning");
  }
}

let pendingMoveSessionIds = [];

function openMoveFocusedSessionModal() {
  if (state.selectedBatchIds && state.selectedBatchIds.size > 0) {
    openMoveCalendarModal(Array.from(state.selectedBatchIds));
    return;
  }
  if (!state.focusedId) return;
  openMoveCalendarModal([state.focusedId]);
}

function openBatchMoveModal() {
  if (!state.selectedBatchIds || state.selectedBatchIds.size === 0) return;
  openMoveCalendarModal(Array.from(state.selectedBatchIds));
}

function openMoveCalendarModal(ids) {
  if (!Array.isArray(ids) || ids.length === 0) return;
  pendingMoveSessionIds = ids;

  const subEl = document.getElementById("moveCalSub");
  if (subEl) subEl.textContent = `Записей к переносу: ${ids.length}`;

  const sel = document.getElementById("moveTargetSelect");
  const customGroup = document.getElementById("moveCustomKeyGroup");
  const customInp = document.getElementById("moveCustomKeyInput");
  if (!sel) return;

  const activeKey = (state.config && state.config.active_calendar) ? state.config.active_calendar : "";
  const cals = Array.isArray(state.calendars) && state.calendars.length > 0
    ? state.calendars
    : [{ key: "", label: "Основной (mycal)", active: activeKey === "" }];

  const otherCals = cals.filter(c => c.key !== activeKey);
  let html = "";
  for (const c of otherCals) {
    html += `<option value="${escapeHtml(c.key)}">🗂️ ${escapeHtml(c.label)}</option>`;
  }
  html += `<option value="__custom__">➕ Новый календарь (ввести префикс)...</option>`;
  sel.innerHTML = html;

  if (otherCals.length > 0) {
    sel.value = otherCals[0].key;
    if (customGroup) customGroup.style.display = "none";
  } else {
    sel.value = "__custom__";
    if (customGroup) customGroup.style.display = "flex";
  }
  if (customInp) customInp.value = "";

  openModal("modalMoveCalendar");
}

function onMoveTargetSelectChange(val) {
  const customGroup = document.getElementById("moveCustomKeyGroup");
  const customInp = document.getElementById("moveCustomKeyInput");
  if (customGroup) {
    customGroup.style.display = val === "__custom__" ? "flex" : "none";
  }
  if (val === "__custom__" && customInp) {
    setTimeout(() => customInp.focus(), 50);
  }
}

async function handleMoveCalendarSubmit(e) {
  if (e && typeof e.preventDefault === "function") e.preventDefault();
  if (!pendingMoveSessionIds || pendingMoveSessionIds.length === 0) return;

  const sel = document.getElementById("moveTargetSelect");
  const customInp = document.getElementById("moveCustomKeyInput");
  let targetCalendar = sel ? sel.value : "";
  if (targetCalendar === "__custom__") {
    targetCalendar = customInp ? customInp.value.trim() : "";
    if (!targetCalendar) {
      showToast("Введите префикс целевого календаря", "warning");
      return;
    }
  }

  try {
    await apiFetch("/api/sessions/move", {
      method: "POST",
      body: JSON.stringify({
        ids: pendingMoveSessionIds,
        target_calendar: targetCalendar,
      }),
    });
    closeModal("modalMoveCalendar");
    state.selectedBatchIds.clear();
    pendingMoveSessionIds = [];
    await fetchConfig();
    await refreshData();
  } catch (err) {
    showToast("Ошибка переноса записей: " + err.message, "error");
  }
}

async function exportCurrentSessionsCSV() {
  if (!state.sessions || state.sessions.length === 0) {
    showToast("Нет записей в текущей выборке для экспорта", "warning");
    return;
  }
  const ids = state.sessions.map(s => s.id);
  try {
    const res = await fetch("/api/export?download=true", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ids }),
    });
    if (!res.ok) {
      throw new Error(await res.text());
    }
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    const calPrefix = (state.config && state.config.active_calendar) ? `--${state.config.active_calendar}` : "";
    a.download = `mycal${calPrefix}_export_${new Date().toISOString().slice(0, 10)}.csv`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  } catch (err) {
    showToast("Ошибка экспорта CSV: " + err.message, "error");
  }
}

function triggerImportFile() {
  const inp = document.getElementById("importFileInput");
  if (inp) {
    inp.value = "";
    inp.click();
  }
}

async function handleImportFileSelected(input) {
  if (!input || !input.files || input.files.length === 0) return;
  const file = input.files[0];
  try {
    const content = await file.text();
    const ext = file.name.toLowerCase().endsWith(".json") ? "json" : "csv";
    const res = await apiFetch("/api/import", {
      method: "POST",
      body: JSON.stringify({
        format: ext,
        filename: file.name,
        content,
      }),
    });
    const addedCount = res.added !== undefined ? res.added : (res.imported || 0);
    showToast(`Импорт завершён:\n• Добавлено: ${addedCount}\n• Пропущено дубликатов: ${res.skipped || 0}`, "success");
    await Promise.all([fetchTypes(), fetchStatuses()]);
    await refreshData();
  } catch (err) {
    showToast("Ошибка импорта файла: " + err.message, "error");
  } finally {
    input.value = "";
  }
}
