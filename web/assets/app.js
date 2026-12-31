(function () {
  const app = document.querySelector("#app");
  const toastRegion = document.querySelector("#toast-region");
  const themeKey = "absen_pkl_theme";
  const state = {
    token: localStorage.getItem(AbsenAPI.TOKEN_KEY),
    user: null,
    page: "dashboard",
    status: null,
    records: [],
    recap: null,
    dashboardMonth: null,
    holidays: [],
    month: today().slice(0, 7),
    adminUsers: [],
    adminReport: null,
    adminError: "",
    adminFilters: {
      periode: "harian",
      tanggal: today(),
      dari: "",
      sampai: "",
      status: "",
      q: "",
      user_id: "",
    },
    adminRequest: 0,
    adminSearchTimer: null,
    clockFields: { lokasi: "", catatan: "", alasan: "" },
    clockErrors: {},
    selfie: null,
    stream: null,
    lateVisible: false,
  };

  function today() {
    const date = new Date();
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  }

  function currentMonth() {
    return today().slice(0, 7);
  }

  function pad(value) {
    return String(value).padStart(2, "0");
  }

  function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, character => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;",
    })[character]);
  }

  function applyTheme(theme) {
    const selected = theme === "light" ? "light" : "dark";
    document.documentElement.dataset.theme = selected;
    document.documentElement.style.colorScheme = selected;
    try {
      localStorage.setItem(themeKey, selected);
    } catch {
      // The UI still works if browser storage is unavailable.
    }
    return selected;
  }

  function currentTheme() {
    try {
      return localStorage.getItem(themeKey) === "light" ? "light" : "dark";
    } catch {
      return "dark";
    }
  }

  applyTheme(currentTheme());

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
    const clean = String(path || "").trim().replace(/\\/g, "/").replace(/^\/+/, "");
    return clean ? `${AbsenAPI.BASE_URL}/${clean}` : "";
  }

  function toast(message, type) {
    const item = document.createElement("div");
    item.className = `toast${type === "error" ? " toast-error" : ""}`;
    item.setAttribute("role", type === "error" ? "alert" : "status");
    item.textContent = message;
    toastRegion.append(item);
    window.setTimeout(() => item.remove(), 4500);
  }

  async function api(path, options) {
    try {
      return await AbsenAPI.request(path, options);
    } catch (error) {
      if (error.status === 401 && state.token) logout(false, "Sesi berakhir. Silakan masuk kembali.");
      throw error;
    }
  }

  function icon(name, className) {
    const paths = {
      home: '<path d="m3 10 9-7 9 7"/><path d="M5 9v11h14V9M9 20v-6h6v6"/>',
      history: '<path d="M4 19V5M4 19h17"/><path d="m7 15 3-4 3 2 5-7"/>',
      calendar: '<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 10h18"/>',
      users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>',
      monitor: '<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8M12 17v4"/>',
      key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m11 12 9-9M15 8l3 3M17 6l3 3"/>',
      logout: '<path d="M10 17l5-5-5-5M15 12H3"/><path d="M12 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-6"/>',
      camera: '<path d="M14 5h-4L8 7H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2-2Z"/><circle cx="12" cy="13" r="3"/>',
      download: '<path d="M12 3v12M7 10l5 5 5-5M5 21h14"/>',
      close: '<path d="m18 6-12 12M6 6l12 12"/>',
      sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.42 1.42m11.3 11.3 1.42 1.42M2 12h2m16 0h2M4.93 19.07l1.42-1.42m11.3-11.3 1.42-1.42"/>',
      moon: '<path d="M20.9 13A9 9 0 0 1 11 3.1 9 9 0 1 0 20.9 13Z"/>',
      mark: '<path d="M12 3.5 19 7v5c0 4.2-2.8 7.1-7 8.5C7.8 19.1 5 16.2 5 12V7l7-3.5Z"/><path d="m9 12 2 2 4-4"/>',
      check: '<path d="m5 12 4 4L19 6"/>',
      arrow: '<path d="M5 12h14M13 6l6 6-6 6"/>',
    };
    return `<svg class="${className || "icon"}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths[name] || ""}</svg>`;
  }

  function badge(status, kind) {
    const text = String(status || "Belum Absen");
    const normalized = text.toLowerCase();
    const tone = kind || (
      normalized.includes("terlambat") ? "amber" :
        normalized.includes("izin") ? "sky" :
          normalized.includes("sakit") ? "indigo" :
            normalized.includes("tidak") || normalized.includes("belum") ? "rose" :
              normalized.includes("hadir") || normalized.includes("bekerja") || normalized.includes("selesai") ? "green" : "neutral"
    );
    return `<span class="status-badge ${tone}"><span class="status-dot"></span>${escapeHtml(text)}</span>`;
  }

  function navItems() {
    const items = [
      ["dashboard", "Hari ini", "home"],
      ["history", "Riwayat", "history"],
      ["holidays", "Hari libur", "calendar"],
    ];
    if (state.user?.role === "admin") {
      items.push(["admin-monitor", "Monitoring", "monitor"]);
      items.push(["admin-users", "Kelola user", "users"]);
    }
    items.push(["password", "Password", "key"]);
    return items;
  }

  function navLink([page, label, iconName], mobile) {
    return `<button type="button" class="nav-link${state.page === page ? " active" : ""}" data-page="${page}" aria-current="${state.page === page ? "page" : "false"}">${icon(iconName)}<span>${label}</span></button>`;
  }

  function themeButton(extraClass) {
    const light = currentTheme() === "light";
    return `<button class="theme-toggle ${extraClass || ""}" type="button" data-action="toggle-theme" aria-label="Aktifkan tema ${light ? "Obsidian Glass" : "Warm Stone"}" title="Ganti tema">${icon(light ? "moon" : "sun")}</button>`;
  }

  function renderAuth() {
    app.innerHTML = `<main class="auth-layout">
      <div class="auth-tools">${themeButton()}</div>
      <section class="auth-card">
        <div class="auth-brand">${icon("mark", "brand-mark")}<span>Absen PKL</span></div>
        <div class="eyebrow">RUANG KEHADIRAN</div>
        <h1>Selamat datang.</h1>
        <p class="auth-copy">Masuk untuk mencatat dan melihat kehadiranmu.</p>
        <form id="auth-form" class="form-stack">
          <label for="auth-email">Email</label>
          <input id="auth-email" name="email" type="email" autocomplete="email" placeholder="nama@email.com" required>
          <label for="auth-password">Password</label>
          <input id="auth-password" name="password" type="password" autocomplete="current-password" placeholder="Password akun" required>
          <button class="button button-primary auth-submit" type="submit">Masuk ${icon("arrow")}</button>
        </form>
        <p class="auth-note">Akun dibuat oleh admin.</p>
      </section>
      <p class="auth-footer">Kehadiran yang rapi, langkah yang lebih tenang.</p>
    </main>`;
  }

  function renderShell(content) {
    const admin = state.user?.role === "admin";
    const initials = escapeHtml((state.user?.nama || "U").trim().slice(0, 1).toUpperCase());
    const name = escapeHtml(state.user?.nama || "Pengguna");
    const links = navItems();
    app.innerHTML = `<div class="workspace">
      <header class="desktop-topbar glass-panel">
        <a class="brand-lockup" href="#" data-page="dashboard" aria-label="Absen PKL, beranda">${icon("mark", "brand-mark")}<span>Absen PKL</span><span class="role-pill">${admin ? "Admin" : "Peserta PKL"}</span></a>
        <nav class="desktop-nav" aria-label="Navigasi utama">${links.map(item => navLink(item)).join("")}</nav>
        <div class="desktop-account">
          ${themeButton()}
          <span class="avatar">${initials}</span><span class="account-name">${name}</span>
          <button type="button" class="button button-logout" data-action="logout">${icon("logout")}<span>Keluar</span></button>
        </div>
      </header>
      <header class="mobile-header glass-panel">
        <a class="mobile-brand" href="#" data-page="dashboard">${icon("mark", "brand-mark")}<span>Absen PKL</span></a>
        <div class="mobile-account">
          ${themeButton()}
          <span class="avatar" title="${name}">${initials}</span>
          <button type="button" class="button button-logout" data-action="logout">${icon("logout")}<span>Keluar</span></button>
        </div>
      </header>
      <main class="main-content"><div class="page-content">${content}</div></main>
      <nav class="mobile-nav glass-panel" aria-label="Navigasi bawah">${links.map(item => navLink(item, true)).join("")}</nav>
    </div>`;
  }

  function isLateNow() {
    const date = new Date();
    return date.getHours() > 8 || (
      date.getHours() === 8 && (date.getMinutes() > 0 || date.getSeconds() >= 1)
    );
  }

  function greeting() {
    const hour = new Date().getHours();
    if (hour < 11) return "Selamat pagi";
    if (hour < 15) return "Selamat siang";
    if (hour < 18) return "Selamat sore";
    return "Selamat malam";
  }

  function todayRecord() {
    return state.records.find(record => String(record.tanggal).slice(0, 10) === today());
  }

  function progressPercent() {
    const now = new Date();
    const currentMinutes = now.getHours() * 60 + now.getMinutes();
    const start = 8 * 60;
    const end = 17 * 60;
    return Math.max(0, Math.min(100, ((currentMinutes - start) / (end - start)) * 100));
  }

  function renderMissing() {
    if (state.user?.role === "admin" || !state.status?.perlu_alasan || !state.status.hari_bolong?.length) return "";
    return `<section class="notice-card">
      <div><strong>Ada hari kerja yang belum tercatat</strong><p>Lengkapi keterangan untuk tanggal berikut.</p></div>
      <div class="missing-list">${state.status.hari_bolong.map(date => `<button class="chip" type="button" data-action="open-izin" data-date="${escapeHtml(date)}">${formatDate(date, { day: "numeric", month: "short" })} · Isi izin</button>`).join("")}</div>
    </section>`;
  }

  function fieldError(name) {
    return state.clockErrors[name] ? `<span class="field-error" data-error="${name}" role="alert">${escapeHtml(state.clockErrors[name])}</span>` : `<span class="field-error" data-error="${name}" role="alert"></span>`;
  }

  function clockChecklist(late) {
    const locationOk = Boolean(state.clockFields.lokasi.trim());
    const noteOk = Boolean(state.clockFields.catatan.trim());
    const reasonOk = !late || Boolean(state.clockFields.alasan.trim());
    const cameraOk = Boolean(state.selfie);
    return `<ul class="completion-list" aria-label="Kelengkapan clock-in">
      ${checkItem("Lokasi", locationOk)}
      ${checkItem("Catatan", noteOk)}
      ${late ? checkItem("Alasan", reasonOk) : `<li class="complete"><span>${icon("check")}</span>Alasan tidak diperlukan</li>`}
      ${checkItem("Kamera", cameraOk)}
    </ul>`;
  }

  function checkItem(label, completed) {
    return `<li class="${completed ? "complete" : ""}"><span>${completed ? icon("check") : ""}</span>${label}</li>`;
  }

  function renderContextPanel() {
    const recap = state.recap || {};
    const upcoming = state.holidays.find(holiday => holiday.tanggal >= today());
    const recent = state.records.slice(0, 3);
    const statusText = state.status?.is_libur
      ? state.status.keterangan || "Hari libur"
      : state.status?.pesan || "Hari kerja berjalan.";
    return `<aside class="context-column">
      <section class="context-card month-context">
        <div class="section-heading"><div><span class="eyebrow">RINGKASAN BULAN</span><h2>${formatDate(`${currentMonth()}-01`, { month: "long", year: "numeric" })}</h2></div><button type="button" class="icon-button" data-page="history" aria-label="Buka riwayat">${icon("arrow")}</button></div>
        <div class="mini-stat-grid">
          ${miniStat("Hadir", recap.total_hadir ?? 0)}
          ${miniStat("Terlambat", recap.total_terlambat ?? 0)}
          ${miniStat("Izin / Sakit", `${recap.total_izin ?? 0} / ${recap.total_sakit ?? 0}`)}
          ${miniStat("Jam kerja", recap.total_jam_kerja || "0 jam 0 menit")}
        </div>
      </section>
      <section class="context-card">
        <div class="section-heading"><div><span class="eyebrow">KONTEKS HARI INI</span><h2>${state.status?.is_libur ? "Jadwal hari ini" : "Jadwal & aktivitas"}</h2></div></div>
        <p class="context-note">${escapeHtml(statusText)}</p>
        ${upcoming ? `<div class="upcoming-holiday"><span class="tiny-label">LIBUR TERDEKAT</span><strong>${formatDate(upcoming.tanggal)}</strong><span>${escapeHtml(upcoming.keterangan)}</span></div>` : ""}
        <div class="recent-list"><span class="tiny-label">ABSENSI TERAKHIR</span>
          ${recent.length ? recent.map(record => `<div class="recent-row"><span class="recent-date">${formatDate(record.tanggal, { day: "numeric", month: "short" })}</span>${badge(record.status)}</div>`).join("") : `<p class="empty-note">Belum ada riwayat absensi.</p>`}
        </div>
      </section>
    </aside>`;
  }

  function miniStat(label, value) {
    return `<div class="mini-stat"><span>${escapeHtml(label)}</span><strong class="tabular">${escapeHtml(value ?? "—")}</strong></div>`;
  }

  function renderDashboard() {
    const record = todayRecord();
    const late = isLateNow();
    state.lateVisible = late;
    const hasClockIn = Boolean(record?.clock_in);
    const finished = Boolean(record?.clock_out);
    const holiday = Boolean(state.status?.is_libur);
    const stateLabel = holiday ? state.status?.keterangan || "Libur" : finished ? "Selesai" : hasClockIn ? "Sedang Bekerja" : record ? record.status : "Belum Absen";
    const stateTone = holiday ? "neutral" : finished || hasClockIn ? "green" : record ? undefined : "neutral";
    const clockAction = holiday
      ? `<p class="action-note">Hari ini tidak memerlukan clock-in.</p>`
      : hasClockIn
        ? `<div class="clock-complete"><span>${icon("check")}</span><div><strong>${finished ? "Kehadiran hari ini selesai" : "Clock-in sudah tercatat"}</strong><p>${finished ? `Durasi kerja ${escapeHtml(record.durasi_teks || "—")}.` : "Jangan lupa clock-out sebelum pulang."}</p></div>${finished ? "" : `<button class="button button-primary" type="button" data-action="clock-out">Clock-out ${icon("arrow")}</button>`}</div>`
        : record
          ? `<div class="clock-complete"><span>${icon("check")}</span><div><strong>${escapeHtml(record.status)}</strong><p>${escapeHtml(record.alasan || "Keterangan hari ini sudah tercatat.")}</p></div></div>`
          : `<form id="clockin-form" class="clockin-form" novalidate>
            <div class="form-field">
              <label for="clock-location">Lokasi kerja <span class="required">*</span></label>
              <div class="chip-row">
                ${["WFO Kantor", "WFH", "Lapangan"].map(value => `<button class="chip${state.clockFields.lokasi === value ? " selected" : ""}" type="button" data-location="${value}">${value}</button>`).join("")}
              </div>
              <input id="clock-location" name="lokasi_kerja" value="${escapeHtml(state.clockFields.lokasi)}" placeholder="Pilih chip atau ketik lokasi" autocomplete="off" aria-describedby="clock-location-error" class="${state.clockErrors.lokasi ? "is-invalid" : ""}">
              ${fieldError("lokasi")}
            </div>
            <div class="form-field">
              <label for="clock-note">Catatan / aktivitas hari ini <span class="required">*</span></label>
              <textarea id="clock-note" name="catatan" rows="3" placeholder="Tuliskan aktivitas yang akan dikerjakan hari ini" aria-describedby="clock-note-error" class="${state.clockErrors.catatan ? "is-invalid" : ""}">${escapeHtml(state.clockFields.catatan)}</textarea>
              ${fieldError("catatan")}
            </div>
            <div id="clock-reason-wrap" class="form-field" ${late ? "" : "hidden"}>
              <label for="clock-reason">Alasan keterlambatan <span class="required">*</span></label>
              <textarea id="clock-reason" name="alasan" rows="2" placeholder="Tuliskan alasan keterlambatan" aria-describedby="clock-reason-error" class="${state.clockErrors.alasan ? "is-invalid" : ""}">${escapeHtml(state.clockFields.alasan)}</textarea>
              ${fieldError("alasan")}
            </div>
            <div class="checklist-row">${clockChecklist(late)}</div>
            <button class="button button-primary clockin-button" type="submit">${icon("camera")} Buka kamera & clock-in ${icon("arrow")}</button>
          </form>`;
    renderShell(`<div class="page-heading dashboard-heading">
      <div><div class="eyebrow">RUANG KEHADIRAN</div><h1>${greeting()}, ${escapeHtml((state.user?.nama || "Pengguna").split(" ")[0])}.</h1><p>${formatDate(today(), { weekday: "long", day: "numeric", month: "long", year: "numeric" })}</p></div>
      <div class="hero-clock"><strong id="clock-time" class="tabular">--:--:--</strong><span>WAKTU LOKAL</span></div>
    </div>
    ${renderMissing()}
    <div class="bento-grid">
      <section class="attendance-card bento-hero">
        <div class="hero-card-heading">
          <div><span class="eyebrow">STATUS HARI INI</span><div class="hero-status">${badge(stateLabel, stateTone)}</div></div>
          <div class="hero-date">${formatDate(today(), { day: "2-digit", month: "short" })}</div>
        </div>
        <div class="hero-time tabular" id="hero-time">--:--:--</div>
        <div class="work-progress" aria-label="Progres jam kerja"><div class="progress-meta"><span>08:00</span><span>JAM KERJA</span><span>17:00</span></div><div class="progress-track"><span style="width:${progressPercent()}%"></span></div></div>
        ${record && hasClockIn ? `<div class="today-times"><div><span>MASUK</span><strong class="tabular">${formatTime(record.clock_in)}</strong></div><div><span>PULANG</span><strong class="tabular">${formatTime(record.clock_out)}</strong></div><div><span>DURASI</span><strong>${escapeHtml(record.durasi_teks || "—")}</strong></div></div>` : ""}
        ${clockAction}
      </section>
      ${renderContextPanel()}
    </div>`);
    updateClock();
  }

  function renderHistory() {
    const recap = state.recap || {};
    const details = recap.detail_kehadiran || [];
    renderShell(`<div class="page-heading"><div><div class="eyebrow">RIWAYAT PRIBADI</div><h1>Rekap bulanan</h1><p>Rekap dan detail kehadiranmu.</p></div><input class="month-picker" id="month-filter" type="month" aria-label="Pilih bulan" value="${escapeHtml(state.month)}"></div>
      <div class="stat-grid">${stat("Hadir", recap.total_hadir)}${stat("Terlambat", recap.total_terlambat)}${stat("Izin", recap.total_izin)}${stat("Sakit", recap.total_sakit)}${stat("Total jam kerja", recap.total_jam_kerja || "0 jam 0 menit")}</div>
      <section class="table-card"><div class="table-scroll"><table><thead><tr><th>Tanggal</th><th>Masuk</th><th>Pulang</th><th>Durasi</th><th>Lokasi kerja</th><th>Foto</th><th>Catatan</th><th>Status</th></tr></thead><tbody>
      ${details.length ? details.map(row => attendanceRow(row, false)).join("") : `<tr><td colspan="8" class="empty-row">Belum ada data pada bulan ini.</td></tr>`}
      </tbody></table></div></section>`);
  }

  function attendanceRow(row, admin) {
    const who = admin ? `<td>${escapeHtml(row.nama)}</td>` : "";
    const photo = row.foto_bukti
      ? `<button class="photo-thumb-button" type="button" data-action="detail-record" data-id="${Number(row.id)}" aria-label="Lihat foto bukti">${`<img class="photo-thumb" src="${escapeHtml(photoUrl(row.foto_bukti))}" alt="Foto selfie">`}</button>`
      : "—";
    const note = String(row.catatan || "").trim();
    const detail = `<button class="link-button" type="button" data-action="detail-record" data-id="${Number(row.id)}">${escapeHtml(note || row.alasan || "Detail")}</button>`;
    return `<tr><td>${formatDate(row.tanggal)}</td>${who}<td>${formatTime(row.clock_in)}</td><td>${formatTime(row.clock_out)}</td><td>${escapeHtml(row.durasi_teks || "—")}</td><td>${escapeHtml(row.lokasi_kerja || "—")}</td><td>${photo}</td><td class="note-cell">${detail}</td><td>${badge(row.status)}</td></tr>`;
  }

  function stat(label, value) {
    return `<article class="stat-card"><span>${escapeHtml(label)}</span><strong class="tabular">${escapeHtml(value ?? "—")}</strong></article>`;
  }

  function renderHolidays() {
    const admin = state.user?.role === "admin";
    renderShell(`<div class="page-heading"><div><div class="eyebrow">KALENDER KERJA</div><h1>Hari libur</h1><p>Jadwal libur yang berlaku untuk kehadiran.</p></div></div>
      ${admin ? `<section class="holiday-admin">
        <form id="holiday-form" class="inline-form"><label class="sr-only" for="holiday-date">Tanggal</label><input id="holiday-date" name="tanggal" type="date" required><label class="sr-only" for="holiday-name">Keterangan</label><input id="holiday-name" name="keterangan" placeholder="Nama hari libur" required><button class="button button-primary" type="submit">Tambah libur</button></form>
        <form id="sync-form" class="inline-form"><label class="sr-only" for="sync-year">Tahun sinkronisasi</label><input id="sync-year" name="tahun" type="number" min="2000" max="2100" value="${new Date().getFullYear()}"><button class="button button-secondary" type="submit">Sinkron libur nasional</button></form>
      </section>` : ""}
      <section class="table-card"><div class="table-scroll"><table><thead><tr><th>Tanggal</th><th>Keterangan</th>${admin ? "<th>Aksi</th>" : ""}</tr></thead><tbody>
      ${state.holidays.length ? state.holidays.map(holiday => `<tr><td>${formatDate(holiday.tanggal)}</td><td>${escapeHtml(holiday.keterangan)}</td>${admin ? `<td><button class="icon-button danger" type="button" data-action="delete-holiday" data-id="${Number(holiday.id)}" aria-label="Hapus hari libur">${icon("close")}</button></td>` : ""}</tr>`).join("") : `<tr><td colspan="${admin ? 3 : 2}" class="empty-row">Belum ada hari libur terdaftar.</td></tr>`}
      </tbody></table></div></section>`);
  }

  function renderPassword() {
    renderShell(`<div class="page-heading"><div><div class="eyebrow">KEAMANAN AKUN</div><h1>Ganti password</h1><p>Gunakan password baru minimal 6 karakter.</p></div></div>
      <section class="form-card"><form id="password-form" class="form-stack">
        <label for="password-old">Password lama</label><input id="password-old" name="password_lama" type="password" autocomplete="current-password" required>
        <label for="password-new">Password baru</label><input id="password-new" name="password_baru" type="password" autocomplete="new-password" minlength="6" required>
        <label for="password-confirm">Konfirmasi password baru</label><input id="password-confirm" name="konfirmasi_password" type="password" autocomplete="new-password" minlength="6" required>
        <button class="button button-primary" type="submit">Simpan password</button>
      </form></section>`);
  }

  function renderAdminUsers() {
    renderShell(`<div class="page-heading"><div><div class="eyebrow">ADMINISTRASI</div><h1>Kelola user</h1><p>Tambah dan atur akun peserta maupun admin.</p></div><button class="button button-primary" type="button" data-action="add-user">Tambah user ${icon("arrow")}</button></div>
      <section class="table-card"><div class="table-scroll"><table><thead><tr><th>Nama</th><th>Email</th><th>Role</th><th>Status akun</th><th>Aksi</th></tr></thead><tbody>
      ${state.adminUsers.length ? state.adminUsers.map(user => `<tr><td>${escapeHtml(user.nama)}</td><td>${escapeHtml(user.email)}</td><td>${badge(user.role, user.role === "admin" ? "sky" : "neutral")}</td><td>${badge(user.is_active ? "Aktif" : "Nonaktif", user.is_active ? "green" : "rose")}</td><td><div class="row-actions"><button class="button button-small button-secondary" type="button" data-action="edit-user" data-id="${Number(user.id)}">Edit</button><button class="icon-button danger" type="button" data-action="delete-user" data-id="${Number(user.id)}" aria-label="Hapus ${escapeHtml(user.nama)}">${icon("close")}</button></div></td></tr>`).join("") : `<tr><td colspan="5" class="empty-row">Belum ada user.</td></tr>`}
      </tbody></table></div></section>`);
  }

  function adminParams() {
    const filters = state.adminFilters;
    const params = new URLSearchParams();
    params.set("periode", filters.periode || "semua");
    if (filters.tanggal) params.set("tanggal", filters.tanggal);
    if (filters.dari && filters.sampai) {
      params.set("dari", filters.dari);
      params.set("sampai", filters.sampai);
      params.delete("tanggal");
    }
    if (filters.status) params.set("status", filters.status);
    if (filters.q.trim()) params.set("q", filters.q.trim());
    if (filters.user_id) params.set("user_id", filters.user_id);
    return params;
  }

  function adminRangeError() {
    const filters = state.adminFilters;
    if (Boolean(filters.dari) !== Boolean(filters.sampai)) {
      return "Isi kedua tanggal rentang: Dari dan Sampai.";
    }
    if (filters.status === "tidak_masuk" && filters.periode === "semua" && !filters.dari) {
      return "Untuk melihat Tidak Masuk, pilih Harian, Mingguan, Bulanan, atau isi rentang Dari dan Sampai.";
    }
    return "";
  }

  function renderAdminMonitor(focusTarget) {
    const focusedElement = focusTarget || document.activeElement;
    const focusedId = focusedElement?.id;
    const caretStart = typeof focusedElement?.selectionStart === "number" ? focusedElement.selectionStart : null;
    const caretEnd = typeof focusedElement?.selectionEnd === "number" ? focusedElement.selectionEnd : null;
    const report = state.adminReport || {};
    const summary = report.ringkasan || {};
    const filters = state.adminFilters;
    const records = report.data || [];
    const noShows = report.tidak_masuk || [];
    const error = state.adminError || adminRangeError();
    renderShell(`<div class="page-heading"><div><div class="eyebrow">ADMINISTRASI</div><h1>Monitoring & export</h1><p>Ringkasan kehadiran dan laporan per periode.</p></div><button class="button button-primary" type="button" data-action="export-excel" ${error ? "disabled" : ""}>${icon("download")} Export Excel (.xlsx)</button></div>
      <section class="filters-card">
        <div class="segmented" role="group" aria-label="Periode laporan">
          ${["harian", "mingguan", "bulanan", "semua"].map(period => `<button type="button" data-filter-period="${period}" class="${filters.periode === period ? "active" : ""}" aria-pressed="${filters.periode === period}">${period[0].toUpperCase()}${period.slice(1)}</button>`).join("")}
        </div>
        <div class="filter-grid">
          <label><span>Tanggal acuan</span><input id="admin-tanggal" type="date" value="${escapeHtml(filters.tanggal)}"></label>
          <label><span>Dari</span><input id="admin-dari" type="date" value="${escapeHtml(filters.dari)}"></label>
          <label><span>Sampai</span><input id="admin-sampai" type="date" value="${escapeHtml(filters.sampai)}"></label>
          <label><span>User</span><select id="admin-user"><option value="">Semua user</option>${state.adminUsers.map(user => `<option value="${Number(user.id)}" ${String(filters.user_id) === String(user.id) ? "selected" : ""}>${escapeHtml(user.nama)}</option>`).join("")}</select></label>
          <label><span>Status</span><select id="admin-status"><option value="">Semua status</option>${["hadir", "terlambat", "izin", "sakit", "tidak_masuk"].map(status => `<option value="${status}" ${filters.status === status ? "selected" : ""}>${status === "tidak_masuk" ? "Tidak Masuk" : status[0].toUpperCase() + status.slice(1)}</option>`).join("")}</select></label>
          <label class="search-filter"><span>Pencarian</span><input id="admin-q" type="search" placeholder="Nama, alasan, lokasi, catatan" value="${escapeHtml(filters.q)}"></label>
        </div>
        ${error ? `<p class="filter-error" role="alert">${escapeHtml(error)}</p>` : ""}
      </section>
      <div class="stat-grid">${stat("Hadir", summary.total_hadir)}${stat("Terlambat", summary.total_terlambat)}${stat("Izin", summary.total_izin)}${stat("Sakit", summary.total_sakit)}${stat("Tidak masuk", summary.total_tidak_masuk)}${stat("Durasi kerja", summary.total_durasi_teks)}</div>
      <section class="table-card"><div class="table-heading"><h2>Data absensi</h2><span>${escapeHtml(report.periode || filters.periode)}</span></div><div class="table-scroll"><table><thead><tr><th>Tanggal</th><th>Nama</th><th>Masuk</th><th>Pulang</th><th>Durasi</th><th>Lokasi kerja</th><th>Foto</th><th>Catatan</th><th>Status</th></tr></thead><tbody>
      ${records.length ? records.map(row => attendanceRow(row, true)).join("") : `<tr><td colspan="9" class="empty-row">${error ? "Perbaiki filter untuk melihat laporan." : "Tidak ada data pada filter ini."}</td></tr>`}
      </tbody></table></div></section>
      <section class="table-card missing-table"><div class="table-heading"><h2>Hari kerja tanpa keterangan</h2><span>${noShows.length} hari</span></div><div class="table-scroll"><table><thead><tr><th>Nama</th><th>Email</th><th>Tanggal</th><th>Status</th></tr></thead><tbody>
      ${noShows.length ? noShows.map(item => `<tr><td>${escapeHtml(item.nama)}</td><td>${escapeHtml(item.email)}</td><td>${formatDate(item.tanggal)}</td><td>${badge(item.status || "Tidak Masuk")}</td></tr>`).join("") : `<tr><td colspan="4" class="empty-row">${filters.periode === "semua" && !filters.dari ? "Pilih periode atau rentang tanggal untuk menghitung Tidak Masuk." : "Tidak ada hari tanpa keterangan dalam rentang ini."}</td></tr>`}
      </tbody></table></div></section>`);
    if (focusedId) {
      const replacement = document.getElementById(focusedId);
      replacement?.focus({ preventScroll: true });
      if (replacement && caretStart !== null && typeof replacement.setSelectionRange === "function") {
        replacement.setSelectionRange(caretStart, caretEnd);
      }
    }
  }

  function render() {
    if (!state.token || !state.user) {
      renderAuth();
      return;
    }
    if (state.user.role !== "admin" && (state.page === "admin-monitor" || state.page === "admin-users")) {
      state.page = "dashboard";
    }
    switch (state.page) {
      case "history": renderHistory(); break;
      case "holidays": renderHolidays(); break;
      case "password": renderPassword(); break;
      case "admin-monitor": renderAdminMonitor(); break;
      case "admin-users": renderAdminUsers(); break;
      default: state.page = "dashboard"; renderDashboard();
    }
  }

  function normalizeRecords(payload) {
    if (Array.isArray(payload)) return payload;
    return Array.isArray(payload?.data) ? payload.data : [];
  }

  async function loadDashboard() {
    const month = currentMonth();
    state.dashboardMonth = month;
    try {
      const [status, absences, recap, holidays] = await Promise.all([
        api("/absen/status-harian"),
        api("/absen/saya"),
        api(`/absen/rekap?bulan=${encodeURIComponent(month)}`),
        api("/holidays"),
      ]);
      state.status = status;
      state.records = normalizeRecords(absences);
      state.recap = recap;
      state.holidays = Array.isArray(holidays) ? holidays : [];
    } catch (error) {
      toast(error.message, "error");
    }
    render();
  }

  async function loadHistory() {
    try {
      const [recap, absences] = await Promise.all([
        api(`/absen/rekap?bulan=${encodeURIComponent(state.month)}`),
        api("/absen/saya"),
      ]);
      state.recap = recap;
      state.records = normalizeRecords(absences);
    } catch (error) {
      toast(error.message, "error");
    }
    render();
  }

  async function loadHolidays() {
    try {
      const holidays = await api("/holidays");
      state.holidays = Array.isArray(holidays) ? holidays : [];
    } catch (error) {
      toast(error.message, "error");
    }
    render();
  }

  async function loadAdminUsers() {
    const result = await api("/admin/users");
    state.adminUsers = Array.isArray(result?.data) ? result.data : [];
  }

  async function loadAdminMonitor() {
    const focusedElement = document.activeElement;
    const requestId = ++state.adminRequest;
    state.adminError = adminRangeError();
    if (state.adminError) {
      state.adminReport = null;
      renderAdminMonitor(focusedElement);
      return;
    }
    try {
      const [users, report] = await Promise.all([
        loadAdminUsers(),
        api(`/admin/absen?${adminParams().toString()}`),
      ]);
      if (requestId !== state.adminRequest) return;
      state.adminReport = report;
      state.adminError = "";
    } catch (error) {
      if (requestId !== state.adminRequest) return;
      state.adminReport = null;
      state.adminError = error.message;
    }
    if (state.page === "admin-monitor") renderAdminMonitor(focusedElement);
    else render();
  }

  function updateClock() {
    const now = new Date();
    const text = new Intl.DateTimeFormat("id-ID", {
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hour12: false,
    }).format(now);
    const clock = document.querySelector("#clock-time");
    const heroClock = document.querySelector("#hero-time");
    if (clock) clock.textContent = text;
    if (heroClock) heroClock.textContent = text;

    const isLate = isLateNow();
    if (state.page === "dashboard" && isLate !== state.lateVisible) {
      const wrap = document.querySelector("#clock-reason-wrap");
      if (wrap) wrap.hidden = !isLate;
      state.lateVisible = isLate;
      updateClockChecklist();
    }
    if (state.page === "dashboard" && state.dashboardMonth !== null && state.dashboardMonth !== currentMonth()) {
      void loadDashboard();
    }
  }

  function logout(showToast, message) {
    stopCamera();
    state.token = null;
    state.user = null;
    state.records = [];
    state.status = null;
    state.recap = null;
    state.selfie = null;
    state.clockFields = { lokasi: "", catatan: "", alasan: "" };
    localStorage.removeItem(AbsenAPI.TOKEN_KEY);
    localStorage.removeItem("absen_pkl_user");
    render();
    if (showToast) toast(message || "Kamu sudah keluar.", "info");
  }

  function setTheme() {
    applyTheme(currentTheme() === "dark" ? "light" : "dark");
    render();
  }

  function setFieldError(name, message) {
    const input = document.querySelector(`#clock-${name}`);
    const messageNode = document.querySelector(`[data-error="${name}"]`);
    if (input) {
      input.classList.toggle("is-invalid", Boolean(message));
      if (message) input.setAttribute("aria-invalid", "true");
      else input.removeAttribute("aria-invalid");
    }
    if (messageNode) messageNode.textContent = message || "";
    if (message) state.clockErrors[name] = message;
    else delete state.clockErrors[name];
  }

  function updateClockChecklist() {
    const list = document.querySelector(".checklist-row");
    if (list) list.innerHTML = clockChecklist(isLateNow());
    const send = document.querySelector("#camera-send");
    if (send) send.disabled = clockInErrors(true).length > 0;
  }

  function clockInErrors(requirePhoto) {
    const late = isLateNow();
    const errors = [];
    if (!state.clockFields.lokasi.trim()) errors.push(["lokasi", "Lokasi kerja wajib diisi."]);
    if (!state.clockFields.catatan.trim()) errors.push(["catatan", "Catatan aktivitas wajib diisi."]);
    if (late && !state.clockFields.alasan.trim()) errors.push(["alasan", "Alasan keterlambatan wajib diisi setelah pukul 08.00."]);
    if (requirePhoto && !state.selfie) errors.push(["kamera", "Ambil foto selfie sebelum mengirim."]);
    return errors;
  }

  function validateClockIn(requirePhoto, focusFirst) {
    const errors = clockInErrors(requirePhoto);
    ["lokasi", "catatan", "alasan"].forEach(name => setFieldError(name, ""));
    errors.forEach(([name, message]) => {
      if (name !== "kamera") setFieldError(name, message);
    });
    if (errors.length && focusFirst) {
      if (errors[0][0] === "kamera") {
        toast(errors[0][1], "error");
      } else {
        document.querySelector(`#clock-${errors[0][0]}`)?.focus();
      }
    }
    updateClockChecklist();
    return errors.length === 0;
  }

  function rememberClockField(input) {
    const key = input.id === "clock-location" ? "lokasi" : input.id === "clock-note" ? "catatan" : "alasan";
    state.clockFields[key] = input.value;
    if (input.value.trim()) setFieldError(key, "");
    updateClockChecklist();
  }

  async function openCamera() {
    if (!validateClockIn(false, true)) return;
    if (!navigator.mediaDevices?.getUserMedia) {
      toast("Browser ini tidak mendukung akses kamera. Buka aplikasi melalui localhost atau HTTPS.", "error");
      return;
    }
    const dialog = getCameraDialog();
    state.selfie = null;
    updateClockChecklist();
    const video = dialog.querySelector("#camera-video");
    const canvas = dialog.querySelector("#camera-canvas");
    video.hidden = false;
    canvas.hidden = true;
    dialog.querySelector("#camera-capture").hidden = false;
    dialog.querySelector("#camera-repeat").hidden = true;
    dialog.querySelector("#camera-send").hidden = true;
    dialog._selfie = null;
    dialog.showModal();
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: "user" },
        audio: false,
      });
      if (!dialog.open) {
        stream.getTracks().forEach(track => track.stop());
        return;
      }
      state.stream = stream;
      video.srcObject = stream;
    } catch (error) {
      stopCamera();
      dialog.close();
      const message = error?.name === "NotAllowedError"
        ? "Izin kamera ditolak. Aktifkan izin kamera di browser lalu coba lagi."
        : "Kamera tidak tersedia. Pastikan perangkat memiliki kamera yang dapat digunakan.";
      toast(message, "error");
    }
  }

  function getCameraDialog() {
    let dialog = document.querySelector("#camera-dialog");
    if (dialog) return dialog;
    dialog = document.createElement("dialog");
    dialog.id = "camera-dialog";
    dialog.className = "glass-dialog";
    dialog.innerHTML = `<section class="dialog-card camera-dialog-card">
      <button class="icon-button dialog-close" type="button" data-action="close-modal" aria-label="Tutup kamera">${icon("close")}</button>
      <div class="eyebrow">FOTO BUKTI</div><h2>Ambil selfie</h2>
      <div class="camera-viewfinder"><video id="camera-video" autoplay playsinline muted></video><canvas id="camera-canvas" hidden></canvas><span class="camera-live"><i></i>KAMERA AKTIF</span></div>
      <p class="camera-hint">Pastikan wajah terlihat jelas dan berada di dalam bingkai.</p>
      <div class="dialog-actions"><button id="camera-capture" class="button button-primary" type="button">Ambil foto</button><button id="camera-repeat" class="button button-secondary" type="button" hidden>Ulangi</button><button id="camera-send" class="button button-primary" type="button" hidden disabled>Kirim clock-in</button></div>
    </section>`;
    document.body.append(dialog);
    return dialog;
  }

  function stopCamera() {
    if (state.stream) state.stream.getTracks().forEach(track => track.stop());
    state.stream = null;
    const video = document.querySelector("#camera-video");
    if (video) video.srcObject = null;
  }

  function findRecord(id) {
    return state.records.find(record => String(record.id) === String(id)) ||
      (state.adminReport?.data || []).find(record => String(record.id) === String(id));
  }

  function openDetail(record) {
    if (!record) {
      toast("Detail absensi tidak tersedia.", "error");
      return;
    }
    let dialog = document.querySelector("#detail-dialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "detail-dialog";
      dialog.className = "glass-dialog";
      document.body.append(dialog);
    }
    const imageUrl = photoUrl(record.foto_bukti);
    dialog.innerHTML = `<section class="dialog-card detail-card">
      <button class="icon-button dialog-close" type="button" data-action="close-modal" aria-label="Tutup detail">${icon("close")}</button>
      <div class="eyebrow">DETAIL ABSENSI</div><h2>${formatDate(record.tanggal)}</h2>
      ${record.nama ? `<p class="detail-person">${escapeHtml(record.nama)} · ${badge(record.status)}</p>` : ""}
      ${imageUrl ? `<button class="lightbox-image" type="button" data-action="lightbox"><img class="detail-photo" src="${escapeHtml(imageUrl)}" alt="Foto bukti absensi"></button>` : ""}
      <dl><dt>Masuk</dt><dd>${formatTime(record.clock_in)}</dd><dt>Pulang</dt><dd>${formatTime(record.clock_out)}</dd>
      <dt>Durasi</dt><dd>${escapeHtml(record.durasi_teks || "—")}</dd><dt>Lokasi kerja</dt><dd>${escapeHtml(record.lokasi_kerja || "—")}</dd>
      <dt>Alasan</dt><dd>${escapeHtml(record.alasan || "—")}</dd><dt>Catatan</dt><dd>${escapeHtml(record.catatan || "—")}</dd></dl>
    </section>`;
    dialog.showModal();
  }

  function openLightbox() {
    const detail = document.querySelector("#detail-dialog");
    const source = detail?.querySelector(".detail-photo")?.src;
    if (!source) return;
    let dialog = document.querySelector("#lightbox-dialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "lightbox-dialog";
      dialog.className = "glass-dialog lightbox-dialog";
      document.body.append(dialog);
    }
    dialog.innerHTML = `<button class="icon-button dialog-close" type="button" data-action="close-modal" aria-label="Tutup foto">${icon("close")}</button><img src="${escapeHtml(source)}" alt="Foto bukti absensi ukuran penuh">`;
    dialog.showModal();
  }

  function openUserModal(user) {
    let dialog = document.querySelector("#user-dialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "user-dialog";
      dialog.className = "glass-dialog";
      document.body.append(dialog);
    }
    dialog.innerHTML = `<form class="dialog-card" id="user-form" novalidate>
      <button class="icon-button dialog-close" type="button" data-action="close-modal" aria-label="Tutup form">${icon("close")}</button>
      <div class="eyebrow">PENGELOLAAN AKUN</div><h2>${user ? "Edit user" : "Tambah user"}</h2>
      <input type="hidden" name="id" value="${Number(user?.id || 0) || ""}">
      <label for="user-name">Nama lengkap</label><input id="user-name" name="nama" value="${escapeHtml(user?.nama || "")}" required>
      <label for="user-email">Email</label><input id="user-email" name="email" type="email" value="${escapeHtml(user?.email || "")}" required>
      <label for="user-password">Password ${user ? "(kosongkan jika tidak diubah)" : ""}</label><input id="user-password" name="password" type="password" ${user ? "" : "required"} minlength="6">
      <label for="user-role">Role</label><select id="user-role" name="role"><option value="user" ${user?.role === "user" ? "selected" : ""}>Peserta</option><option value="admin" ${user?.role === "admin" ? "selected" : ""}>Admin</option></select>
      <label class="check-label"><input name="is_active" type="checkbox" ${user ? (user.is_active ? "checked" : "") : "checked"}> Akun aktif</label>
      <p class="field-error" id="user-form-error" role="alert"></p>
      <div class="dialog-actions"><button class="button button-secondary" type="button" data-action="close-modal">Batal</button><button class="button button-primary" type="submit">Simpan user</button></div>
    </form>`;
    dialog.querySelector('[name="id"]').value = user ? String(user.id) : "";
    dialog.showModal();
  }

  function validateUserForm(form) {
    const name = form.elements.namedItem("nama");
    const email = form.elements.namedItem("email");
    const password = form.elements.namedItem("password");
    const id = String(form.elements.namedItem("id").value || "").trim();
    const passwordValue = password.value.trim();
    const message = form.querySelector("#user-form-error");
    const invalidField = !name.value.trim()
      ? [name, "Nama wajib diisi."]
      : !email.value.trim() || !email.validity.valid
        ? [email, "Masukkan alamat email yang valid."]
        : (!id && !passwordValue) || (passwordValue && passwordValue.length < 6)
          ? [password, !passwordValue ? "Password wajib diisi." : "Password minimal 6 karakter."]
          : null;

    form.querySelectorAll(".is-invalid").forEach(field => {
      field.classList.remove("is-invalid");
      field.removeAttribute("aria-invalid");
    });
    if (!invalidField) {
      message.textContent = "";
      return true;
    }

    const [field, error] = invalidField;
    message.textContent = error;
    field.classList.add("is-invalid");
    field.setAttribute("aria-invalid", "true");
    field.focus();
    return false;
  }

  async function saveUser(form) {
    if (!validateUserForm(form)) return;
    const formData = new FormData(form);
    const id = String(formData.get("id") || "");
    const body = {
      nama: String(formData.get("nama") || "").trim(),
      email: String(formData.get("email") || "").trim(),
      role: String(formData.get("role") || "user"),
      is_active: formData.get("is_active") === "on",
    };
    const password = String(formData.get("password") || "").trim();
    if (password) body.password = password;
    let response;
    try {
      response = await api(id ? `/admin/users/${encodeURIComponent(id)}` : "/admin/users", {
        method: id ? "PUT" : "POST",
        body: JSON.stringify(body),
      });
    } catch (error) {
      toast(error.message, "error");
      return;
    }
    toast(response.pesan || "Data user tersimpan.");
    document.querySelector("#user-dialog")?.close();
    try {
      await loadAdminUsers();
      render();
    } catch (error) {
      toast(`Data user tersimpan, tetapi tabel gagal diperbarui: ${error.message}`, "error");
    }
  }

  async function deleteUser(button) {
    if (!window.confirm("Hapus user ini? Riwayat absensi tetap tersimpan.")) return;
    button.disabled = true;
    try {
      const response = await api(`/admin/users/${encodeURIComponent(button.dataset.id)}`, { method: "DELETE" });
      toast(response.pesan || "User dihapus.");
      await loadAdminUsers();
      render();
    } catch (error) {
      toast(error.message, "error");
      button.disabled = false;
    }
  }

  async function exportExcel(button) {
    const error = adminRangeError();
    if (error) {
      state.adminError = error;
      render();
      return;
    }
    button.disabled = true;
    try {
      await AbsenAPI.download(`/admin/absen/export?${adminParams().toString()}`);
      toast("File Excel mulai diunduh.");
    } catch (error) {
      if (error.status === 401) logout(false, "Sesi berakhir. Silakan masuk kembali.");
      else toast(error.message, "error");
    } finally {
      if (button.isConnected) button.disabled = false;
    }
  }

  async function submitClockIn() {
    if (!validateClockIn(true, true)) return;
    const formData = new FormData();
    formData.append("foto", state.selfie, "selfie.jpg");
    formData.append("lokasi_kerja", state.clockFields.lokasi.trim());
    formData.append("catatan", state.clockFields.catatan.trim());
    formData.append("alasan", state.clockFields.alasan.trim());
    const sendButton = document.querySelector("#camera-send");
    if (sendButton) sendButton.disabled = true;
    try {
      const response = await api("/absen/clock-in", { method: "POST", body: formData });
      toast(response.pesan || "Clock-in tercatat.");
      stopCamera();
      document.querySelector("#camera-dialog")?.close();
      state.selfie = null;
      state.clockFields = { lokasi: "", catatan: "", alasan: "" };
      state.clockErrors = {};
      await loadDashboard();
    } catch (error) {
      toast(error.message, "error");
      if (sendButton) sendButton.disabled = false;
    }
  }

  async function clockOut(button) {
    button.disabled = true;
    try {
      const response = await api("/absen/clock-out", {
        method: "POST",
        body: JSON.stringify({}),
      });
      toast(response.pesan || "Clock-out tercatat.");
      await loadDashboard();
    } catch (error) {
      toast(error.message, "error");
      button.disabled = false;
    }
  }

  async function removeHoliday(button) {
    if (!window.confirm("Hapus tanggal libur ini?")) return;
    button.disabled = true;
    try {
      const response = await api(`/holidays/${encodeURIComponent(button.dataset.id)}`, { method: "DELETE" });
      toast(response.pesan || "Hari libur dihapus.");
      await loadHolidays();
    } catch (error) {
      toast(error.message, "error");
      button.disabled = false;
    }
  }

  async function submitHoliday(form) {
    try {
      const response = await api("/holidays", {
        method: "POST",
        body: JSON.stringify(Object.fromEntries(new FormData(form))),
      });
      toast(response.pesan || "Hari libur ditambahkan.");
      await loadHolidays();
    } catch (error) {
      toast(error.message, "error");
    }
  }

  async function syncHolidays(form) {
    const year = new FormData(form).get("tahun");
    try {
      const response = await api(`/holidays/sync?tahun=${encodeURIComponent(year)}`, { method: "POST" });
      const added = (response.data_ditambahkan || []).slice(0, 3).map(item => item.keterangan).join(", ");
      const summary = `${response.pesan}. Ditemukan ${response.total_ditemukan}, ditambahkan ${response.total_ditambah}, dilewati ${response.total_dilewati}${added ? `. Contoh: ${added}` : ""}.`;
      toast(summary);
      await loadHolidays();
    } catch (error) {
      toast(error.message, "error");
    }
  }

  async function changePassword(form) {
    const values = Object.fromEntries(new FormData(form));
    if (values.password_baru !== values.konfirmasi_password) {
      toast("Konfirmasi password baru tidak sama.", "error");
      form.querySelector('[name="konfirmasi_password"]')?.focus();
      return;
    }
    try {
      const response = await api("/me/password", { method: "PUT", body: JSON.stringify(values) });
      toast(response.pesan || "Password diperbarui.");
      form.reset();
    } catch (error) {
      toast(error.message, "error");
    }
  }

  async function handleLogin(form) {
    const button = form.querySelector('[type="submit"]');
    button.disabled = true;
    try {
      const response = await AbsenAPI.json("/login", "POST", Object.fromEntries(new FormData(form)));
      state.token = response.token;
      state.user = response.user;
      localStorage.setItem(AbsenAPI.TOKEN_KEY, response.token);
      localStorage.setItem("absen_pkl_user", JSON.stringify(response.user));
      state.page = "dashboard";
      toast(response.pesan || "Login berhasil.");
      await loadDashboard();
    } catch (error) {
      toast(error.message, "error");
      button.disabled = false;
    }
  }

  document.addEventListener("click", async event => {
    const target = event.target instanceof Element ? event.target : null;
    if (!target) return;

    const nav = target.closest("[data-page]");
    if (nav) {
      event.preventDefault();
      const page = nav.dataset.page;
      if (page === "admin-monitor" || page === "admin-users") {
        if (state.user?.role !== "admin") return;
      }
      if (page === state.page) return;
      state.page = page;
      if (page !== "dashboard") stopCamera();
      render();
      if (page === "dashboard") await loadDashboard();
      else if (page === "history") await loadHistory();
      else if (page === "holidays") await loadHolidays();
      else if (page === "admin-monitor") await loadAdminMonitor();
      else if (page === "admin-users") {
        try {
          await loadAdminUsers();
          render();
        } catch (error) {
          toast(error.message, "error");
        }
      }
      return;
    }

    const action = target.closest("[data-action]");
    if (!action) {
      const period = target.closest("[data-filter-period]");
      if (period) {
        state.adminFilters.periode = period.dataset.filterPeriod;
        await loadAdminMonitor();
        return;
      }
      const locationChip = target.closest("[data-location]");
      if (locationChip) {
        const input = document.querySelector("#clock-location");
        if (input) {
          input.value = locationChip.dataset.location;
          input.dispatchEvent(new Event("input", { bubbles: true }));
        }
      }
      return;
    }

    switch (action.dataset.action) {
      case "logout":
        logout(true, "Kamu sudah keluar.");
        break;
      case "toggle-theme":
        setTheme();
        break;
      case "open-izin": {
        const form = document.querySelector("#izin-form");
        form.reset();
        document.querySelector("#izin-date").value = action.dataset.date || "";
        document.querySelector("#izin-dialog").showModal();
        break;
      }
      case "close-dialog":
      case "close-modal": {
        const dialog = action.closest("dialog");
        if (dialog?.id === "camera-dialog") stopCamera();
        dialog?.close();
        break;
      }
      case "clock-out":
        await clockOut(action);
        break;
      case "detail-record":
        openDetail(findRecord(action.dataset.id));
        break;
      case "lightbox":
        openLightbox();
        break;
      case "add-user":
        openUserModal(null);
        break;
      case "edit-user":
        openUserModal(state.adminUsers.find(user => String(user.id) === action.dataset.id));
        break;
      case "delete-user":
        await deleteUser(action);
        break;
      case "delete-holiday":
        await removeHoliday(action);
        break;
      case "export-excel":
        await exportExcel(action);
        break;
    }
  });

  document.addEventListener("input", event => {
    const target = event.target;
    if (target.form?.id === "user-form") {
      target.classList.remove("is-invalid");
      target.removeAttribute("aria-invalid");
      const message = target.form.querySelector("#user-form-error");
      if (message) message.textContent = "";
    }
    if (target.id === "clock-location" || target.id === "clock-note" || target.id === "clock-reason") {
      rememberClockField(target);
      return;
    }
    if (target.id === "admin-q") {
      state.adminFilters.q = target.value;
      window.clearTimeout(state.adminSearchTimer);
      state.adminSearchTimer = window.setTimeout(() => loadAdminMonitor(), 300);
    }
  });

  document.addEventListener("change", async event => {
    const target = event.target;
    if (target.id === "month-filter") {
      state.month = target.value || state.month;
      await loadHistory();
      return;
    }
    const filterMap = {
      "admin-tanggal": "tanggal",
      "admin-dari": "dari",
      "admin-sampai": "sampai",
      "admin-status": "status",
      "admin-user": "user_id",
    };
    if (filterMap[target.id]) {
      state.adminFilters[filterMap[target.id]] = target.value;
      await loadAdminMonitor();
    }
  });

  document.addEventListener("submit", async event => {
    event.preventDefault();
    const target = event.target;
    if (!(target instanceof Element)) return;
    const form = target.closest("form");
    if (!(form instanceof HTMLFormElement)) return;
    if (form.id === "auth-form") {
      await handleLogin(form);
    } else if (form.id === "clockin-form") {
      if (validateClockIn(false, true)) await openCamera();
    } else if (form.id === "password-form") {
      await changePassword(form);
    } else if (form.id === "holiday-form") {
      await submitHoliday(form);
    } else if (form.id === "sync-form") {
      await syncHolidays(form);
    } else if (target.closest("#user-form")) {
      await saveUser(target.closest("#user-form"));
    } else if (form.id === "izin-form") {
      try {
        const response = await api("/absen/izin", {
          method: "POST",
          body: JSON.stringify(Object.fromEntries(new FormData(form))),
        });
        toast(response.pesan || "Keterangan tersimpan.");
        document.querySelector("#izin-dialog").close();
        await loadDashboard();
      } catch (error) {
        toast(error.message, "error");
      }
    }
  });

  document.addEventListener("click", async event => {
    const target = event.target instanceof Element ? event.target : null;
    if (!target) return;
    const capture = target.closest("#camera-capture");
    if (capture) {
      const dialog = document.querySelector("#camera-dialog");
      const video = dialog?.querySelector("#camera-video");
      const canvas = dialog?.querySelector("#camera-canvas");
      if (!video || !canvas || !video.videoWidth || !video.videoHeight) {
        toast("Kamera belum siap. Tunggu sebentar lalu coba lagi.", "error");
        return;
      }
      canvas.width = video.videoWidth;
      canvas.height = video.videoHeight;
      canvas.getContext("2d")?.drawImage(video, 0, 0, canvas.width, canvas.height);
      canvas.toBlob(blob => {
        if (!blob) {
          toast("Foto tidak dapat diproses. Silakan ambil ulang.", "error");
          return;
        }
        state.selfie = blob;
        dialog._selfie = blob;
        video.hidden = true;
        canvas.hidden = false;
        dialog.querySelector("#camera-capture").hidden = true;
        dialog.querySelector("#camera-repeat").hidden = false;
        dialog.querySelector("#camera-send").hidden = false;
        updateClockChecklist();
      }, "image/jpeg", 0.85);
      return;
    }
    const repeat = target.closest("#camera-repeat");
    if (repeat) {
      const dialog = document.querySelector("#camera-dialog");
      state.selfie = null;
      dialog._selfie = null;
      dialog.querySelector("#camera-video").hidden = false;
      dialog.querySelector("#camera-canvas").hidden = true;
      dialog.querySelector("#camera-capture").hidden = false;
      repeat.hidden = true;
      dialog.querySelector("#camera-send").hidden = true;
      updateClockChecklist();
      return;
    }
    const send = target.closest("#camera-send");
    if (send) await submitClockIn();
  });

  document.addEventListener("close", event => {
    if (event.target?.id === "camera-dialog") stopCamera();
  }, true);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden && state.stream) stopCamera();
  });
  window.addEventListener("pagehide", stopCamera);

  async function initialize() {
    applyTheme(currentTheme());
    if (!state.token) {
      renderAuth();
      return;
    }
    try {
      const response = await api("/me");
      state.user = response?.user || null;
      if (!state.user) throw new Error("Profil akun tidak tersedia.");
    } catch (error) {
      if (error.status === 401) {
        logout(false, "Sesi berakhir.");
      } else {
        toast(error.message, "error");
        logout(false);
      }
      return;
    }
    render();
    await loadDashboard();
  }

  window.setInterval(updateClock, 1000);
  initialize();
})();
