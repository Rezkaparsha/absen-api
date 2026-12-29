(function () {
  const app = document.querySelector("#app");
  const dialog = document.querySelector("#izin-dialog");
  const izinForm = document.querySelector("#izin-form");
  const initialDate = new Date();
  const state = {
    token: localStorage.getItem(AbsenAPI.TOKEN_KEY),
    user: readStoredUser(),
    page: "dashboard",
    authMode: "login",
    loading: false,
    status: null,
    records: [],
    recap: null,
    holidays: [],
    month: `${initialDate.getFullYear()}-${String(initialDate.getMonth() + 1).padStart(2, "0")}`,
    selfie: null,
    selfieUrl: "",
  };

  function readStoredUser() {
    try {
      return JSON.parse(localStorage.getItem("absen_pkl_user") || "null");
    } catch {
      return null;
    }
  }

  function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (char) => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;",
    })[char]);
  }

  function todayString() {
    const date = new Date();
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
  }

  function formatDate(value, options) {
    if (!value) return "—";
    const date = new Date(`${String(value).slice(0, 10)}T12:00:00`);
    return new Intl.DateTimeFormat("id-ID", options || {
      day: "numeric",
      month: "long",
      year: "numeric",
    }).format(date);
  }

  function formatTime(value) {
    if (!value) return "—";
    return new Intl.DateTimeFormat("id-ID", {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    }).format(new Date(value));
  }

  function photoUrl(path) {
    if (!path) return "";
    return `${AbsenAPI.BASE_URL}/${String(path).replace(/\\/g, "/").replace(/^\/+/, "")}`;
  }

  function toast(message, type) {
    const region = document.querySelector("#toast-region");
    const item = document.createElement("div");
    item.className = `toast${type === "error" ? " toast-error" : ""}`;
    item.textContent = message;
    region.append(item);
    window.setTimeout(() => item.remove(), 4200);
  }

  async function api(path, options) {
    try {
      return await AbsenAPI.request(path, options);
    } catch (error) {
      if (error.status === 401 && state.token) {
        logout(false);
        toast("Sesi berakhir. Silakan masuk kembali.", "error");
      }
      throw error;
    }
  }

  function icon(name, className) {
    const paths = {
      mark: '<path d="M12 3.5 19 7v5c0 4.2-2.8 7.1-7 8.5C7.8 19.1 5 16.2 5 12V7l7-3.5Z"/><path d="m9 12 2 2 4-4"/>',
      home: '<path d="m3 10 9-7 9 7"/><path d="M5 9v11h14V9M9 20v-6h6v6"/>',
      chart: '<path d="M4 19V5M4 19h17"/><path d="m7 15 3-4 3 2 5-7"/>',
      calendar: '<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 10h18"/>',
      clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
      arrow: '<path d="M5 12h14M13 6l6 6-6 6"/>',
      camera: '<path d="M14 5h-4L8 7H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2-2Z"/><circle cx="12" cy="13" r="3"/>',
      plus: '<path d="M12 5v14M5 12h14"/>',
      trash: '<path d="M4 7h16M10 11v6M14 11v6M5 7l1 14h12l1-14M9 7V4h6v3"/>',
      logout: '<path d="M10 17l5-5-5-5M15 12H3"/><path d="M12 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-6"/>',
      close: '<path d="m18 6-12 12M6 6l12 12"/>',
    };
    return `<svg class="${className || "icon"}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths[name] || ""}</svg>`;
  }

  function renderAuth() {
    const isRegister = state.authMode === "register";
    app.innerHTML = `
      <main class="auth-layout">
        <div class="auth-brand">${icon("mark", "brand-mark")}<span>Absen PKL</span></div>
        <section class="auth-card glass-panel">
          <div class="eyebrow">RUANG KEHADIRAN DIGITAL</div>
          <h1>${isRegister ? "Buat akunmu." : "Selamat datang."}</h1>
          <p class="muted">${isRegister ? "Mulai catat perjalanan PKL-mu dengan rapi." : "Masuk untuk melihat dan mencatat kehadiranmu."}</p>
          <div class="auth-switch" role="tablist" aria-label="Jenis autentikasi">
            <button type="button" role="tab" aria-selected="${!isRegister}" class="${!isRegister ? "active" : ""}" data-auth-mode="login">Masuk</button>
            <button type="button" role="tab" aria-selected="${isRegister}" class="${isRegister ? "active" : ""}" data-auth-mode="register">Daftar</button>
          </div>
          <form id="auth-form" class="form-stack">
            ${isRegister ? '<label for="auth-name">Nama lengkap</label><input id="auth-name" name="nama" autocomplete="name" placeholder="Nama sesuai identitas" required />' : ""}
            <label for="auth-email">Email</label>
            <input id="auth-email" name="email" type="email" autocomplete="email" placeholder="nama@email.com" required />
            <label for="auth-password">Password</label>
            <input id="auth-password" name="password" type="password" minlength="6" autocomplete="${isRegister ? "new-password" : "current-password"}" placeholder="Minimal 6 karakter" required />
            <button class="button button-primary auth-submit" type="submit">${isRegister ? "Buat akun" : "Masuk"} ${icon("arrow")}</button>
          </form>
          <p class="auth-note">Akses pribadi untuk aktivitas PKL-mu.</p>
        </section>
        <div class="auth-foot">Kehadiran yang tertata, hari yang lebih tenang.</div>
      </main>`;
  }

  function navItem(page, label, iconName) {
    return `<button type="button" class="nav-link${state.page === page ? " active" : ""}" data-page="${page}">${icon(iconName)}<span>${label}</span></button>`;
  }

  function renderShell(content) {
    const userName = escapeHtml(state.user?.nama || "Siswa");
    app.innerHTML = `
      <div class="app-shell">
        <aside class="sidebar glass-panel">
          <div class="brand">${icon("mark", "brand-mark")}<span>Absen PKL</span></div>
          <div class="nav-caption">RUANG KERJA</div>
          <nav class="main-nav" aria-label="Navigasi utama">
            ${navItem("dashboard", "Dashboard", "home")}
            ${navItem("history", "Rekap & riwayat", "chart")}
            ${navItem("holidays", "Hari libur", "calendar")}
          </nav>
          <div class="sidebar-bottom">
            <div class="profile-mini"><span class="avatar">${escapeHtml((state.user?.nama || "S").slice(0, 1).toUpperCase())}</span><div><strong>${userName}</strong><span>Peserta PKL</span></div></div>
            <button type="button" class="nav-link logout-link" data-action="logout">${icon("logout")}<span>Keluar</span></button>
          </div>
        </aside>
        <main class="main-area">
          <header class="topbar"><div class="mobile-brand">${icon("mark", "brand-mark")}<span>Absen PKL</span></div><div class="topbar-right"><span class="today-label">${formatDate(todayString(), { weekday: "long", day: "numeric", month: "long" })}</span><span class="avatar avatar-small">${escapeHtml((state.user?.nama || "S").slice(0, 1).toUpperCase())}</span></div></header>
          <div class="page-content">${content}</div>
        </main>
      </div>`;
  }

  function statusBadge(status) {
    const value = status || "Belum ada";
    const normalized = value.toLowerCase();
    const kind = normalized.includes("terlambat") ? "amber" :
      normalized.includes("izin") ? "blue" :
        normalized.includes("sakit") ? "rose" :
          normalized.includes("hadir") ? "green" : "neutral";
    return `<span class="status-badge ${kind}"><span></span>${escapeHtml(value)}</span>`;
  }

  function todayRecord() {
    return state.records.find((record) => record.tanggal === todayString());
  }

  function renderMissingDays() {
    if (!state.status?.perlu_alasan || !state.status.hari_bolong?.length) return "";
    return `<section class="notice-card glass-panel"><div class="notice-icon">${icon("calendar")}</div><div class="notice-copy"><strong>Lengkapi keterangan kehadiran</strong><p>${escapeHtml(state.status.pesan || "Ada hari kerja tanpa catatan kehadiran.")}</p><div class="missing-days">${state.status.hari_bolong.map((date) => `<div class="missing-day"><span>${formatDate(date, { day: "numeric", month: "short", year: "numeric" })}</span><button class="button button-small button-quiet" type="button" data-action="open-izin" data-date="${escapeHtml(date)}">Isi alasan</button></div>`).join("")}</div></div></section>`;
  }

  function renderDashboard() {
    if (state.loading) {
      renderShell('<div class="skeleton skeleton-heading"></div><div class="skeleton-grid"><div class="skeleton"></div><div class="skeleton"></div></div>');
      return;
    }
    const record = todayRecord();
    const isHoliday = state.status?.is_libur;
    const lateRequired = new Date().getHours() >= 8 && (new Date().getHours() > 8 || new Date().getMinutes() > 0 || new Date().getSeconds() > 0);
    const clockedIn = Boolean(record?.clock_in);
    const clockedOut = Boolean(record?.clock_out);
    const photo = record?.foto_bukti ? `<img class="selfie-result" src="${escapeHtml(photoUrl(record.foto_bukti))}" alt="Foto bukti kehadiran" />` : "";
    renderShell(`
      <section class="page-heading"><div><div class="eyebrow">DASHBOARD</div><h1>Halo, ${escapeHtml(state.user?.nama || "Siswa")}.</h1><p class="muted">Semoga kegiatan PKL-mu hari ini berjalan lancar.</p></div><div class="live-clock"><span id="clock-time">--:--:--</span><small>WAKTU SEKARANG</small></div></section>
      ${state.status?.is_libur ? `<section class="holiday-banner glass-panel">${icon("calendar")}<div><strong>Hari ini hari libur</strong><p>${escapeHtml(state.status.keterangan || "Tidak perlu melakukan absensi hari ini.")}</p></div></section>` : ""}
      ${renderMissingDays()}
      <section class="dashboard-grid">
        <article class="glass-panel attendance-card">
          <div class="card-topline"><div><div class="eyebrow">KEHADIRAN HARI INI</div><h2>${formatDate(todayString(), { weekday: "long", day: "numeric", month: "long" })}</h2></div>${record ? statusBadge(record.status) : statusBadge("Belum absen")}</div>
          <div class="time-pair"><div><span>Masuk</span><strong class="tabular-nums">${formatTime(record?.clock_in)}</strong></div><div class="time-divider"></div><div><span>Pulang</span><strong class="tabular-nums">${formatTime(record?.clock_out)}</strong></div></div>
          ${record?.durasi_teks ? `<div class="duration-line">${icon("clock")} Total kerja <strong>${escapeHtml(record.durasi_teks)}</strong></div>` : ""}
          <div class="attendance-actions">
            ${!clockedIn && !isHoliday ? `<button class="button button-primary clock-in-button" type="button" data-action="clock-in" ${lateRequired && !state.clockReason?.trim() ? "disabled" : ""}>${icon("arrow")} Clock-in</button>` : ""}
            ${clockedIn && !clockedOut ? `<button class="button button-primary" type="button" data-action="clock-out">${icon("clock")} Clock-out</button>` : ""}
            ${clockedOut ? `<div class="done-message">${icon("mark")} Kehadiran hari ini sudah selesai.</div>` : ""}
          </div>
          ${lateRequired && !clockedIn && !isHoliday ? `<div class="late-field"><label for="clock-reason">Alasan keterlambatan <span>(wajib setelah 08.00)</span></label><textarea id="clock-reason" rows="2" placeholder="Jelaskan alasan keterlambatanmu...">${escapeHtml(state.clockReason || "")}</textarea></div>` : ""}
          ${record?.alasan ? `<p class="record-reason"><strong>Catatan:</strong> ${escapeHtml(record.alasan)}</p>` : ""}
        </article>
        <article class="glass-panel selfie-card">
          <div class="eyebrow">BUKTI KEHADIRAN</div><h2>Selfie saat absen</h2><p class="muted">Ambil foto sebagai bukti kehadiran hari ini.</p>
          ${photo}
          <label class="upload-zone" for="selfie-input">${icon("camera")}<span>${state.selfie ? escapeHtml(state.selfie.name) : "Ambil atau pilih foto"}</span><small>JPG, PNG, WEBP · Maks. 5 MB</small></label>
          <input id="selfie-input" class="visually-hidden" type="file" accept="image/*" capture="user" ${clockedIn ? "" : "disabled"} />
          ${state.selfieUrl ? `<img class="selfie-preview" src="${escapeHtml(state.selfieUrl)}" alt="Preview foto selfie" />` : ""}
          <button class="button button-secondary upload-button" type="button" data-action="upload-photo" ${!state.selfie || !record?.id ? "disabled" : ""}>Unggah foto</button>
          ${!clockedIn ? '<small class="upload-hint">Clock-in terlebih dahulu untuk mengunggah selfie.</small>' : ""}
        </article>
      </section>
      <section class="quick-summary"><div class="summary-label">RINGKASAN HARI INI</div><div class="summary-items"><div><span>Status</span>${record ? statusBadge(record.status) : "<strong>Menunggu clock-in</strong>"}</div><div><span>Jam masuk</span><strong class="tabular-nums">${formatTime(record?.clock_in)}</strong></div><div><span>Durasi kerja</span><strong>${escapeHtml(record?.durasi_teks || "Belum tersedia")}</strong></div></div></section>`);
    updateClock();
  }

  function monthRecords() {
    return (state.records || []).filter((record) => String(record.tanggal || "").startsWith(state.month));
  }

  function renderHistory() {
    const recap = state.recap || {};
    const cards = [
      ["Hadir", recap.total_hadir || 0, "green"],
      ["Terlambat", recap.total_terlambat || 0, "amber"],
      ["Izin", recap.total_izin || 0, "blue"],
      ["Sakit", recap.total_sakit || 0, "rose"],
    ];
    const records = monthRecords().slice().sort((a, b) => b.tanggal.localeCompare(a.tanggal));
    renderShell(`
      <section class="page-heading history-heading"><div><div class="eyebrow">REKAP KEHADIRAN</div><h1>Rekap & riwayat</h1><p class="muted">Tinjau catatan kehadiran dan waktu kerjamu.</p></div><label class="month-picker"><span>Bulan</span><input id="month-filter" type="month" value="${escapeHtml(state.month)}" /></label></section>
      <section class="stat-grid">${cards.map(([label, count, kind]) => `<article class="stat-card glass-panel"><span class="stat-label">${label}</span><strong class="stat-value tabular-nums">${count}</strong><span class="stat-mark ${kind}"></span></article>`).join("")}</section>
      <section class="work-total glass-panel"><div><span class="eyebrow">TOTAL WAKTU KERJA</span><strong>${escapeHtml(recap.total_jam_kerja || "0 jam 0 menit")}</strong></div><span>${recap.total_data || 0} catatan pada periode ini</span></section>
      <section class="history-section"><div class="section-title"><div><div class="eyebrow">AKTIVITAS</div><h2>Riwayat kehadiran</h2></div><span class="muted">${records.length} catatan</span></div>
        ${records.length ? `<div class="history-list">${records.map((record) => `<article class="history-row glass-panel"><div class="history-date"><span>${formatDate(record.tanggal, { day: "2-digit" })}</span><div><strong>${formatDate(record.tanggal, { weekday: "long", month: "long", year: "numeric" })}</strong><small>${formatTime(record.clock_in)}${record.clock_out ? ` — ${formatTime(record.clock_out)}` : ""}</small></div></div><div class="history-meta">${statusBadge(record.status)}<span class="history-duration">${escapeHtml(record.durasi_teks || "—")}</span></div>${record.foto_bukti ? `<a class="photo-link" href="${escapeHtml(photoUrl(record.foto_bukti))}" target="_blank" rel="noopener" aria-label="Lihat foto bukti">${icon("camera")}<img src="${escapeHtml(photoUrl(record.foto_bukti))}" alt="Foto bukti ${escapeHtml(record.tanggal)}" /></a>` : ""}</article>`).join("")}</div>` : `<div class="empty-state glass-panel">${icon("calendar")}<strong>Belum ada catatan kehadiran</strong><p>Catatan untuk bulan ini akan tampil di sini.</p></div>`}
      </section>`);
  }

  function renderHolidays() {
    renderShell(`
      <section class="page-heading"><div><div class="eyebrow">KALENDER</div><h1>Hari libur</h1><p class="muted">Kelola tanggal libur yang digunakan dalam kalender absensi.</p></div></section>
      <section class="holiday-layout">
        <form id="holiday-form" class="glass-panel holiday-form"><div class="eyebrow">TAMBAHKAN TANGGAL</div><h2>Hari libur baru</h2><label for="holiday-date">Tanggal</label><input id="holiday-date" name="tanggal" type="date" required /><label for="holiday-name">Keterangan</label><input id="holiday-name" name="keterangan" placeholder="Contoh: Hari Kemerdekaan" required /><button class="button button-primary" type="submit">${icon("plus")} Tambahkan hari libur</button></form>
        <section class="holiday-list-section"><div class="section-title"><div><div class="eyebrow">DAFTAR LIBUR</div><h2>Tanggal terdaftar</h2></div><span class="muted">${state.holidays.length} tanggal</span></div>
          ${state.holidays.length ? `<div class="holiday-list">${state.holidays.map((holiday) => `<article class="holiday-row glass-panel"><span class="holiday-date-icon">${icon("calendar")}</span><div><strong>${formatDate(holiday.tanggal, { day: "numeric", month: "long", year: "numeric" })}</strong><small>${escapeHtml(holiday.keterangan)}</small></div><button class="icon-button delete-button" type="button" data-action="delete-holiday" data-id="${holiday.id}" aria-label="Hapus ${escapeHtml(holiday.keterangan)}">${icon("trash")}</button></article>`).join("")}</div>` : `<div class="empty-state glass-panel">${icon("calendar")}<strong>Belum ada tanggal libur</strong><p>Tambahkan tanggal libur untuk ditampilkan di daftar ini.</p></div>`}
        </section>
      </section>`);
  }

  function render() {
    if (!state.token || !state.user) {
      renderAuth();
      return;
    }
    if (state.page === "history") renderHistory();
    else if (state.page === "holidays") renderHolidays();
    else renderDashboard();
  }

  function updateClock() {
    const target = document.querySelector("#clock-time");
    if (target) {
      target.textContent = new Intl.DateTimeFormat("id-ID", {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        hour12: false,
      }).format(new Date());
    }
    if (state.token && state.page === "dashboard") {
      const current = new Date();
      const shouldAskReason = current.getHours() > 8 || (current.getHours() === 8 && (current.getMinutes() > 0 || current.getSeconds() > 0));
      const hasReasonField = Boolean(document.querySelector("#clock-reason"));
      if (shouldAskReason !== hasReasonField && !todayRecord()?.clock_in && !state.status?.is_libur) {
        renderDashboard();
      }
    }
  }

  async function loadDashboard() {
    state.loading = true;
    render();
    try {
      const [status, records, recap] = await Promise.all([
        api("/absen/status-harian"),
        api("/absen/saya"),
        api(`/absen/rekap?bulan=${encodeURIComponent(state.month)}`),
      ]);
      state.status = status;
      state.records = Array.isArray(records) ? records : [];
      state.recap = recap;
    } catch (error) {
      toast(error.message, "error");
    } finally {
      state.loading = false;
      render();
    }
  }

  async function loadRecap() {
    try {
      const [recap, records] = await Promise.all([
        api(`/absen/rekap?bulan=${encodeURIComponent(state.month)}`),
        api("/absen/saya"),
      ]);
      state.recap = recap;
      state.records = Array.isArray(records) ? records : [];
      render();
    } catch (error) {
      toast(error.message, "error");
    }
  }

  async function loadHolidays() {
    try {
      const result = await api("/holidays");
      state.holidays = Array.isArray(result) ? result : [];
      render();
    } catch (error) {
      toast(error.message, "error");
    }
  }

  async function enterApp() {
    state.page = "dashboard";
    render();
    await loadDashboard();
  }

  function logout(showToast) {
    localStorage.removeItem(AbsenAPI.TOKEN_KEY);
    localStorage.removeItem("absen_pkl_user");
    state.token = null;
    state.user = null;
    state.records = [];
    state.status = null;
    state.recap = null;
    render();
    if (showToast) toast("Kamu sudah keluar dari akun.");
  }

  app.addEventListener("click", async (event) => {
    const modeButton = event.target.closest("[data-auth-mode]");
    if (modeButton) {
      state.authMode = modeButton.dataset.authMode;
      render();
      return;
    }
    const pageButton = event.target.closest("[data-page]");
    if (pageButton) {
      event.preventDefault();
      state.page = pageButton.dataset.page;
      state.selfie = null;
      state.selfieUrl = "";
      render();
      if (state.page === "history") await loadRecap();
      if (state.page === "holidays") await loadHolidays();
      return;
    }
    const action = event.target.closest("[data-action]");
    if (!action) return;

    if (action.dataset.action === "logout") {
      logout(true);
    } else if (action.dataset.action === "open-izin") {
      izinForm.reset();
      document.querySelector("#izin-date").value = action.dataset.date;
      dialog.showModal();
    } else if (action.dataset.action === "close-dialog") {
      dialog.close();
    } else if (action.dataset.action === "clock-in") {
      const reasonInput = document.querySelector("#clock-reason");
      const reason = reasonInput?.value.trim() || "";
      const now = new Date();
      const late = now.getHours() > 8 || (now.getHours() === 8 && (now.getMinutes() > 0 || now.getSeconds() > 0));
      if (late && !reason) {
        toast("Alasan keterlambatan wajib diisi setelah pukul 08.00.", "error");
        reasonInput?.focus();
        return;
      }
      action.disabled = true;
      try {
        const result = await api("/absen/clock-in", {
          method: "POST",
          body: JSON.stringify({ alasan: reason }),
        });
        toast(result.pesan || "Clock-in berhasil dicatat.");
        await loadDashboard();
      } catch (error) {
        toast(error.message, "error");
        action.disabled = false;
      }
    } else if (action.dataset.action === "clock-out") {
      action.disabled = true;
      try {
        const result = await api("/absen/clock-out", { method: "POST" });
        toast(`${result.pesan || "Clock-out berhasil."}${result.data?.durasi_teks ? ` Durasi kerja: ${result.data.durasi_teks}.` : ""}`);
        await loadDashboard();
      } catch (error) {
        toast(error.message, "error");
        action.disabled = false;
      }
    } else if (action.dataset.action === "upload-photo") {
      const record = todayRecord();
      if (!record?.id || !state.selfie) return;
      if (state.selfie.size > 5 * 1024 * 1024) {
        toast("Ukuran foto maksimal 5 MB.", "error");
        return;
      }
      const formData = new FormData();
      formData.append("foto", state.selfie);
      action.disabled = true;
      try {
        const result = await api(`/absen/${record.id}/foto`, { method: "POST", body: formData });
        toast(result.pesan || "Foto selfie berhasil diunggah.");
        state.selfie = null;
        if (state.selfieUrl) URL.revokeObjectURL(state.selfieUrl);
        state.selfieUrl = "";
        await loadDashboard();
      } catch (error) {
        toast(error.message, "error");
        action.disabled = false;
      }
    } else if (action.dataset.action === "delete-holiday") {
      if (!window.confirm("Hapus tanggal libur ini?")) return;
      action.disabled = true;
      try {
        const result = await api(`/holidays/${encodeURIComponent(action.dataset.id)}`, { method: "DELETE" });
        toast(result.pesan || "Hari libur berhasil dihapus.");
        await loadHolidays();
      } catch (error) {
        toast(error.message, "error");
        action.disabled = false;
      }
    }
  });

  app.addEventListener("input", (event) => {
    if (event.target.id === "clock-reason") {
      state.clockReason = event.target.value;
      const late = new Date().getHours() > 8 || (new Date().getHours() === 8 && (new Date().getMinutes() > 0 || new Date().getSeconds() > 0));
      const button = document.querySelector(".clock-in-button");
      if (button) button.disabled = late && !state.clockReason.trim();
    }
  });

  app.addEventListener("change", (event) => {
    if (event.target.id === "month-filter") {
      state.month = event.target.value || state.month;
      loadRecap();
    }
    if (event.target.id === "selfie-input") {
      state.selfie = event.target.files?.[0] || null;
      if (state.selfieUrl) URL.revokeObjectURL(state.selfieUrl);
      state.selfieUrl = state.selfie ? URL.createObjectURL(state.selfie) : "";
      render();
    }
  });

  app.addEventListener("submit", async (event) => {
    event.preventDefault();
    const form = event.target;
    if (form.id === "auth-form") {
      const formData = new FormData(form);
      const isRegister = state.authMode === "register";
      const body = Object.fromEntries(formData.entries());
      const submit = form.querySelector('button[type="submit"]');
      submit.disabled = true;
      submit.textContent = isRegister ? "Mendaftarkan..." : "Memeriksa...";
      try {
        const result = await AbsenAPI.json(isRegister ? "/register" : "/login", "POST", body);
        if (isRegister) {
          state.authMode = "login";
          render();
          toast(result.pesan || "Akun berhasil dibuat. Silakan masuk.");
          return;
        }
        state.token = result.token;
        state.user = result.user;
        localStorage.setItem(AbsenAPI.TOKEN_KEY, result.token);
        localStorage.setItem("absen_pkl_user", JSON.stringify(result.user));
        toast(result.pesan || "Berhasil masuk.");
        await enterApp();
      } catch (error) {
        toast(error.message, "error");
        submit.disabled = false;
        submit.innerHTML = `${isRegister ? "Buat akun" : "Masuk"} ${icon("arrow")}`;
      }
    } else if (form.id === "holiday-form") {
      const body = Object.fromEntries(new FormData(form).entries());
      const submit = form.querySelector('button[type="submit"]');
      submit.disabled = true;
      try {
        const result = await api("/holidays", { method: "POST", body: JSON.stringify(body) });
        toast(result.pesan || "Hari libur berhasil ditambahkan.");
        form.reset();
        await loadHolidays();
      } catch (error) {
        toast(error.message, "error");
        submit.disabled = false;
      }
    }
  });

  izinForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(izinForm).entries());
    const submit = izinForm.querySelector('button[type="submit"]');
    submit.disabled = true;
    try {
      const result = await api("/absen/izin", { method: "POST", body: JSON.stringify(data) });
      dialog.close();
      toast(result.pesan || "Alasan tidak hadir berhasil dicatat.");
      await loadDashboard();
    } catch (error) {
      toast(error.message, "error");
    } finally {
      submit.disabled = false;
    }
  });

  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });

  window.setInterval(updateClock, 1000);
  render();
  if (state.token && state.user) enterApp();
})();
