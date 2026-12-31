(function () {
  const app = document.querySelector("#app");
  const toastRegion = document.querySelector("#toast-region");
  const state = {
    token: localStorage.getItem(AbsenAPI.TOKEN_KEY),
    user: null,
    page: "dashboard",
    loading: false,
    status: null,
    records: [],
    recap: null,
    holidays: [],
    month: new Date().toISOString().slice(0, 7),
    adminUsers: [],
    adminReport: null,
    adminFilters: { periode: "harian", tanggal: today(), dari: "", sampai: "", user_id: "", q: "", status: "" },
    stream: null,
  };

  function today() {
    const d = new Date();
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  }
  function pad(n) { return String(n).padStart(2, "0"); }
  function escapeHtml(v) {
    return String(v ?? "").replace(/[&<>"']/g, c => ({ "&":"&amp;", "<":"&lt;", ">":"&gt;", '"':"&quot;", "'":"&#39;" })[c]);
  }
  function formatDate(v, opts) {
    if (!v) return "-";
    const d = new Date(`${String(v).slice(0, 10)}T12:00:00`);
    return new Intl.DateTimeFormat("id-ID", opts || { day:"numeric", month:"long", year:"numeric" }).format(d);
  }
  function formatTime(v) {
    if (!v) return "-";
    return new Intl.DateTimeFormat("id-ID", { hour:"2-digit", minute:"2-digit", hour12:false }).format(new Date(v));
  }
  function photoUrl(path) {
    const clean = String(path || "").trim().replace(/\\/g, "/").replace(/^\/+/, "");
    return clean ? `${AbsenAPI.BASE_URL}/${clean}` : "";
  }
  function toast(message, type) {
    const el = document.createElement("div");
    el.className = `toast${type === "error" ? " toast-error" : ""}`;
    el.textContent = message;
    toastRegion.append(el);
    setTimeout(() => el.remove(), 4200);
  }
  async function api(path, options) {
    try {
      return await AbsenAPI.request(path, options);
    } catch (error) {
      if (error.status === 401) logout(false, "Sesi berakhir. Silakan masuk kembali.");
      throw error;
    }
  }
  function icon(name) {
    const p = {
      home:'<path d="m3 10 9-7 9 7"/><path d="M5 9v11h14V9M9 20v-6h6v6"/>',
      chart:'<path d="M4 19V5M4 19h17"/><path d="m7 15 3-4 3 2 5-7"/>',
      calendar:'<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 10h18"/>',
      users:'<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>',
      monitor:'<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8M12 17v4"/>',
      key:'<circle cx="7.5" cy="15.5" r="4.5"/><path d="m11 12 9-9M15 8l3 3M17 6l3 3"/>',
      logout:'<path d="M10 17l5-5-5-5M15 12H3"/><path d="M12 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-6"/>',
      camera:'<path d="M14 5h-4L8 7H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2-2Z"/><circle cx="12" cy="13" r="3"/>',
      plus:'<path d="M12 5v14M5 12h14"/>',
      trash:'<path d="M4 7h16M10 11v6M14 11v6M5 7l1 14h12l1-14M9 7V4h6v3"/>',
      mark:'<path d="M12 3.5 19 7v5c0 4.2-2.8 7.1-7 8.5C7.8 19.1 5 16.2 5 12V7l7-3.5Z"/><path d="m9 12 2 2 4-4"/>',
      close:'<path d="m18 6-12 12M6 6l12 12"/>',
      download:'<path d="M12 3v12M7 10l5 5 5-5M5 21h14"/>'
    };
    return `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${p[name] || ""}</svg>`;
  }

  function badge(status) {
    const s = String(status || "Belum ada");
    const n = s.toLowerCase();
    const cls = n.includes("terlambat") ? "amber" : n.includes("izin") ? "blue" : n.includes("sakit") ? "indigo" : n.includes("tidak") ? "rose" : n.includes("hadir") ? "green" : "neutral";
    return `<span class="status-badge ${cls}"><span></span>${escapeHtml(s)}</span>`;
  }

  function renderAuth() {
    app.innerHTML = `<main class="auth-layout">
      <div class="auth-brand">${icon("mark")}<span>Absen PKL</span></div>
      <section class="auth-card"><div class="eyebrow">RUANG KEHADIRAN DIGITAL</div>
        <h1>Selamat datang.</h1><p class="muted">Masuk untuk mencatat dan melihat kehadiranmu.</p>
        <form id="auth-form" class="form-stack">
          <label for="auth-email">Email</label><input id="auth-email" name="email" type="email" autocomplete="email" placeholder="nama@email.com" required>
          <label for="auth-password">Password</label><input id="auth-password" name="password" type="password" autocomplete="current-password" placeholder="Password akun" required>
          <button class="button button-primary auth-submit" type="submit">Masuk ${icon("chart")}</button>
        </form><p class="auth-note">Akun dibuat dan dikelola oleh admin.</p>
      </section></main>`;
  }

  function navItem(page, label, iconName) {
    return `<button type="button" class="nav-link${state.page === page ? " active" : ""}" data-page="${page}">${icon(iconName)}<span>${label}</span></button>`;
  }
  function renderShell(content) {
    const admin = state.user?.role === "admin";
    const name = escapeHtml(state.user?.nama || "Pengguna");
    app.innerHTML = `<div class="app-shell">
      <aside class="sidebar glass-panel">
        <div class="brand">${icon("mark")}<span>Absen PKL</span></div>
        <div class="nav-caption">RUANG KERJA</div>
        <nav class="main-nav">
          ${navItem("dashboard","Absen Hari Ini","home")}
          ${navItem("history","Riwayat Saya","chart")}
          ${navItem("holidays","Hari Libur","calendar")}
          ${admin ? navItem("admin-monitor","Monitoring & Export","monitor")+navItem("admin-users","Kelola User","users") : ""}
          ${navItem("password","Ganti Password","key")}
        </nav>
        <div class="sidebar-bottom">
          <div class="profile-mini"><span class="avatar">${escapeHtml((state.user?.nama || "U").slice(0,1).toUpperCase())}</span><div><strong>${name}</strong><span>${admin ? "Administrator" : "Peserta PKL"}</span></div></div>
          <button type="button" class="nav-link" data-action="logout">${icon("logout")}<span>Keluar</span></button>
        </div>
      </aside>
      <main class="main-area"><header class="topbar"><div class="mobile-brand">${icon("mark")}<span>Absen PKL</span></div><div class="topbar-right"><span class="today-label">${formatDate(today(), { weekday:"long", day:"numeric", month:"long" })}</span><span class="avatar avatar-small">${escapeHtml((state.user?.nama || "U").slice(0,1).toUpperCase())}</span></div></header>
      <div class="page-content">${content}</div></main>
    </div>`;
  }

  function todayRecord() { return state.records.find(r => r.tanggal === today()); }
  function renderMissing() {
    if (!state.status?.perlu_alasan || !state.status.hari_bolong?.length) return "";
    return `<section class="notice-card"><div><strong>Ada hari kerja yang belum tercatat</strong><p>Lengkapi keterangan untuk hari berikut.</p></div>
      <div class="missing-list">${state.status.hari_bolong.map(d => `<button class="chip" type="button" data-action="open-izin" data-date="${escapeHtml(d)}">${formatDate(d, { day:"numeric", month:"short" })}</button>`).join("")}</div></section>`;
  }
  function renderDashboard() {
    const record = todayRecord();
    const nowForLate = new Date();
    const late = nowForLate.getHours() > 8 || (nowForLate.getHours() === 8 && (nowForLate.getMinutes() > 0 || nowForLate.getSeconds() > 0));
    const holiday = state.status?.is_libur;
    renderShell(`<div class="page-heading"><div><div class="eyebrow">HARI INI</div><h1>Absensi</h1><p>${formatDate(today(), { weekday:"long", day:"numeric", month:"long", year:"numeric" })}</p></div><div class="live-clock"><strong id="clock-time">--:--:--</strong><small>WAKTU LOKAL</small></div></div>
      ${renderMissing()}
      ${holiday ? `<section class="holiday-state"><div class="holiday-icon">${icon("calendar")}</div><div><strong>Hari libur</strong><p>${escapeHtml(state.status.keterangan || "")}</p></div></section>` : `<div class="dashboard-grid">
        <section class="attendance-card"><div class="card-head"><div><p class="muted">Status kehadiran</p><h2>${record ? badge(record.status) : "Belum clock-in"}</h2></div><span class="status-badge neutral"><span></span>${record ? "Tercatat" : "Menunggu"}</span></div>
          ${record ? `<div class="time-grid"><div><small>MASUK</small><strong>${formatTime(record.clock_in)}</strong></div><div><small>PULANG</small><strong>${formatTime(record.clock_out)}</strong></div><div><small>DURASI</small><strong>${escapeHtml(record.durasi_teks || "-")}</strong></div></div>` : `<div class="empty-attendance"><p>Mulai hari dengan clock-in dari kamera perangkat.</p></div>`}
          ${late && !record ? `<label for="clock-reason">Alasan keterlambatan <span class="required">*</span></label><textarea id="clock-reason" rows="2" placeholder="Contoh: keterlambatan transportasi"></textarea>` : ""}
          <div class="attendance-actions">${record ? `<button class="button ${record.clock_out ? "button-quiet" : "button-primary"}" type="button" data-action="clock-out" ${record.clock_out ? "disabled" : ""}>${record.clock_out ? "Sudah pulang" : "Clock-out"}</button>` : `<button class="button button-primary" type="button" data-action="open-camera">${icon("camera")} Ambil Kamera & Clock-in</button>`}</div>
        </section>
        <section class="camera-card"><div class="card-head"><div><p class="muted">Lokasi kerja</p><h2>Catatan hari ini</h2></div></div>
          <div class="chip-row" id="location-chips"><button type="button" class="chip" data-location="WFO Kantor">WFO Kantor</button><button type="button" class="chip" data-location="WFH">WFH</button><button type="button" class="chip" data-location="Lapangan">Lapangan</button></div>
          <input id="location-input" type="text" placeholder="WFO Kantor / WFH / Lapangan">
          <textarea id="daily-note" rows="3" placeholder="Catatan atau aktivitas singkat (opsional)"></textarea>
        </section>
      </div>`}`);
    updateClock();
  }

  function renderHistory() {
    const recap = state.recap || {};
    const details = recap.detail_kehadiran || [];
    renderShell(`<div class="page-heading"><div><div class="eyebrow">RIWAYAT PRIBADI</div><h1>Rekap Bulanan</h1></div><input class="month-picker" id="month-filter" type="month" value="${escapeHtml(state.month)}"></div>
      <div class="stat-grid">
        ${stat("Hadir", recap.total_hadir)}${stat("Terlambat", recap.total_terlambat)}${stat("Izin", recap.total_izin)}${stat("Sakit", recap.total_sakit)}${stat("Total Jam", recap.total_jam_kerja || "-")}
      </div>
      <section class="table-card"><div class="table-scroll"><table><thead><tr><th>Tanggal</th><th>Masuk</th><th>Pulang</th><th>Durasi</th><th>Lokasi Kerja</th><th>Foto</th><th>Catatan</th><th>Status</th></tr></thead>
      <tbody>${details.length ? details.map(r => `<tr><td>${formatDate(r.tanggal)}</td><td>${formatTime(r.clock_in)}</td><td>${formatTime(r.clock_out)}</td><td>${escapeHtml(r.durasi_teks || "-")}</td><td>${escapeHtml(r.lokasi_kerja || "-")}</td><td>${r.foto_bukti ? `<button class="photo-link" data-action="detail" data-record='${escapeHtml(JSON.stringify(r))}'>Lihat foto</button>` : "-"}</td><td><button class="link-button" data-action="detail" data-record='${escapeHtml(JSON.stringify(r))}'>${escapeHtml((r.catatan || "-").slice(0, 28))}${(r.catatan || "").length > 28 ? "..." : ""}</button></td><td>${badge(r.status)}</td></tr>`).join("") : `<tr><td colspan="8" class="empty-row">Belum ada data pada bulan ini.</td></tr>`}</tbody></table></div></section>`);
  }
  function stat(label, value) { return `<article class="stat-card"><span>${escapeHtml(label)}</span><strong class="tabular">${escapeHtml(value ?? "-")}</strong></article>`; }

  function renderHolidays() {
    const admin = state.user?.role === "admin";
    renderShell(`<div class="page-heading"><div><div class="eyebrow">KALENDER</div><h1>Hari Libur</h1><p>Daftar tanggal merah dan hari libur nasional.</p></div></div>
      ${admin ? `<section class="holiday-admin"><form id="holiday-form" class="inline-form"><input name="tanggal" type="date" required><input name="keterangan" placeholder="Nama hari libur" required><button class="button button-primary" type="submit">${icon("plus")} Tambah</button></form><form id="sync-form" class="inline-form"><input name="tahun" type="number" min="2000" max="2100" value="${new Date().getFullYear()}"><button class="button button-secondary" type="submit">Sinkron Libur Nasional</button></form></section>` : ""}
      <section class="table-card"><div class="table-scroll"><table><thead><tr><th>Tanggal</th><th>Keterangan</th>${admin ? "<th>Aksi</th>" : ""}</tr></thead><tbody>${state.holidays.length ? state.holidays.map(h => `<tr><td>${formatDate(h.tanggal)}</td><td>${escapeHtml(h.keterangan)}</td>${admin ? `<td><button class="icon-button danger" type="button" data-action="delete-holiday" data-id="${h.id}" aria-label="Hapus">${icon("trash")}</button></td>` : ""}</tr>`).join("") : `<tr><td colspan="${admin ? 3 : 2}" class="empty-row">Belum ada hari libur.</td></tr>`}</tbody></table></div></section>`);
  }

  function renderPassword() {
    renderShell(`<div class="page-heading"><div><div class="eyebrow">KEAMANAN AKUN</div><h1>Ganti Password</h1></div></div><section class="form-card"><form id="password-form" class="form-stack"><label>Password lama</label><input name="password_lama" type="password" required><label>Password baru</label><input name="password_baru" type="password" minlength="6" required><label>Konfirmasi password baru</label><input name="konfirmasi_password" type="password" minlength="6" required><button class="button button-primary" type="submit">Simpan Password</button></form></section>`);
  }

  function renderAdminUsers() {
    const users = state.adminUsers;
    renderShell(`<div class="page-heading"><div><div class="eyebrow">ADMINISTRASI</div><h1>Kelola User</h1></div><button class="button button-primary" type="button" data-action="add-user">${icon("plus")} Tambah User</button></div>
      <section class="table-card"><div class="table-scroll"><table><thead><tr><th>Nama</th><th>Email</th><th>Role</th><th>Status</th><th>Aksi</th></tr></thead><tbody>${users.length ? users.map(u => `<tr><td>${escapeHtml(u.nama)}</td><td>${escapeHtml(u.email)}</td><td>${escapeHtml(u.role)}</td><td><span class="status-badge ${u.is_active ? "green" : "rose"}"><span></span>${u.is_active ? "Aktif" : "Nonaktif"}</span></td><td><div class="row-actions"><button class="button button-small button-secondary" type="button" data-action="edit-user" data-id="${u.id}">Edit</button><button class="icon-button danger" type="button" data-action="delete-user" data-id="${u.id}" aria-label="Hapus">${icon("trash")}</button></div></td></tr>`).join("") : `<tr><td colspan="5" class="empty-row">Belum ada user.</td></tr>`}</tbody></table></div></section>`);
  }

  function adminParams() {
    const f = state.adminFilters;
    const p = new URLSearchParams();
    p.set("periode", f.periode || "semua");
    if (f.periode !== "semua") p.set("tanggal", f.tanggal || today());
    if (f.dari && f.sampai) { p.set("dari", f.dari); p.set("sampai", f.sampai); p.delete("tanggal"); }
    if (f.user_id) p.set("user_id", f.user_id);
    if (f.status) p.set("status", f.status);
    return p;
  }
  function renderAdminMonitor() {
    const r = state.adminReport || {};
    const ring = r.ringkasan || {};
    const query = String(state.adminFilters.q || "").trim().toLowerCase();
    const rows = (r.data || []).filter(row => !query || `${row.nama || ""} ${row.email || ""}`.toLowerCase().includes(query));
    const missing = (r.tidak_masuk || []).filter(row => !query || `${row.nama || ""} ${row.email || ""}`.toLowerCase().includes(query));
    const f = state.adminFilters;
    renderShell(`<div class="page-heading"><div><div class="eyebrow">ADMINISTRASI</div><h1>Monitoring & Export</h1></div><button class="button button-primary" type="button" data-action="export-excel">${icon("download")} Export Excel</button></div>
      <section class="filters-card"><div class="segmented"><button type="button" data-filter-period="harian" class="${f.periode==="harian"?"active":""}">Harian</button><button type="button" data-filter-period="mingguan" class="${f.periode==="mingguan"?"active":""}">Mingguan</button><button type="button" data-filter-period="bulanan" class="${f.periode==="bulanan"?"active":""}">Bulanan</button><button type="button" data-filter-period="semua" class="${f.periode==="semua"?"active":""}">Semua</button></div>
      <div class="filter-grid"><input id="admin-tanggal" type="date" value="${escapeHtml(f.tanggal)}"><input id="admin-dari" type="date" value="${escapeHtml(f.dari)}" title="Dari"><input id="admin-sampai" type="date" value="${escapeHtml(f.sampai)}" title="Sampai"><select id="admin-user"><option value="">Semua user</option>${state.adminUsers.map(u => `<option value="${u.id}" ${String(f.user_id)==String(u.id)?"selected":""}>${escapeHtml(u.nama)}</option>`).join("")}</select><select id="admin-status"><option value="">Semua status</option>${["hadir","terlambat","izin","sakit","tidak_masuk"].map(s => `<option value="${s}" ${f.status===s?"selected":""}>${s.replace("_"," ").replace(/\b\w/g,c=>c.toUpper())}</option>`).join("")}</select><input id="admin-q" placeholder="Cari nama/email" value="${escapeHtml(f.q)}"></div></section>
      <div class="stat-grid">${stat("Hadir", ring.total_hadir)}${stat("Terlambat", ring.total_terlambat)}${stat("Izin", ring.total_izin)}${stat("Sakit", ring.total_sakit)}${stat("Tidak Masuk", ring.total_tidak_masuk)}${stat("Durasi", ring.total_durasi_teks)}</div>
      <section class="table-card"><div class="table-title">Data absensi</div><div class="table-scroll"><table><thead><tr><th>Tanggal</th><th>Nama</th><th>Masuk</th><th>Pulang</th><th>Durasi</th><th>Lokasi Kerja</th><th>Foto</th><th>Catatan</th><th>Status</th></tr></thead><tbody>${rows.length ? rows.map(r => `<tr><td>${formatDate(r.tanggal)}</td><td>${escapeHtml(r.nama)}</td><td>${formatTime(r.clock_in)}</td><td>${formatTime(r.clock_out)}</td><td>${escapeHtml(r.durasi_teks || "-")}</td><td>${escapeHtml(r.lokasi_kerja || "-")}</td><td>${r.foto_bukti ? `<button class="photo-link" data-action="detail" data-record='${escapeHtml(JSON.stringify(r))}'>Lihat foto</button>` : "-"}</td><td><button class="link-button" data-action="detail" data-record='${escapeHtml(JSON.stringify(r))}'>Detail</button></td><td>${badge(r.status)}</td></tr>`).join("") : `<tr><td colspan="9" class="empty-row">Tidak ada data pada periode ini.</td></tr>`}</tbody></table></div></section>
      <section class="table-card missing-table"><div class="table-title">Daftar Tidak Masuk</div><div class="table-scroll"><table><thead><tr><th>Nama</th><th>Email</th><th>Tanggal</th><th>Status</th></tr></thead><tbody>${missing.length ? missing.map(r => `<tr><td>${escapeHtml(r.nama)}</td><td>${escapeHtml(r.email)}</td><td>${formatDate(r.tanggal)}</td><td>${badge("Tidak Masuk")}</td></tr>`).join("") : `<tr><td colspan="4" class="empty-row">Tidak ada daftar tidak masuk pada rentang ini.</td></tr>`}</tbody></table></div></section>`);
  }

  function render() {
    if (!state.token) return renderAuth();
    if (state.page === "dashboard") renderDashboard();
    else if (state.page === "history") renderHistory();
    else if (state.page === "holidays") renderHolidays();
    else if (state.page === "password") renderPassword();
    else if (state.page === "admin-users") renderAdminUsers();
    else if (state.page === "admin-monitor") renderAdminMonitor();
  }

  async function loadDashboard() {
    state.loading = true;
    try {
      const [status, records, recap] = await Promise.all([api("/absen/status-harian"), api("/absen/saya"), api(`/absen/rekap?bulan=${encodeURIComponent(state.month)}`)]);
      state.status = status; state.records = Array.isArray(records) ? records : []; state.recap = recap;
    } catch (error) { toast(error.message, "error"); }
    state.loading = false; render();
  }
  async function loadHistory() {
    try { const [recap, records] = await Promise.all([api(`/absen/rekap?bulan=${encodeURIComponent(state.month)}`), api("/absen/saya")]); state.recap = recap; state.records = Array.isArray(records) ? records : []; } catch(e){toast(e.message,"error");}
    render();
  }
  async function loadHolidays() {
    try { const r = await api("/holidays"); state.holidays = Array.isArray(r) ? r : []; } catch(e){toast(e.message,"error");}
    render();
  }
  async function loadAdminUsers() {
    try { const r = await api("/admin/users"); state.adminUsers = Array.isArray(r.data) ? r.data : []; } catch(e){toast(e.message,"error");}
  }
  async function loadAdminMonitor() {
    try { await loadAdminUsers(); const r = await api(`/admin/absen?${adminParams()}`); state.adminReport = r; } catch(e){toast(e.message,"error");}
    render();
  }

  function logout(show, message) {
    stopCamera();
    localStorage.removeItem(AbsenAPI.TOKEN_KEY);
    state.token = null; state.user = null;
    render();
    if (show) toast(message || "Kamu sudah keluar.", "error");
  }
  function stopCamera() {
    if (state.stream) state.stream.getTracks().forEach(t => t.stop());
    state.stream = null;
  }
  async function openCamera() {
    let dlg = document.querySelector("#camera-dialog");
    if (!dlg) {
      dlg = document.createElement("dialog"); dlg.id="camera-dialog"; dlg.className="glass-dialog";
      dlg.innerHTML=`<div class="dialog-card"><button class="icon-button dialog-close" type="button" data-action="close-modal">${icon("close")}</button><div class="eyebrow">VERIFIKASI Wajah</div><h2>Ambil Foto Selfie</h2><video id="camera-video" autoplay playsinline muted></video><canvas id="camera-canvas" hidden></canvas><div class="dialog-actions"><button id="camera-capture" class="button button-primary" type="button">Ambil Foto</button><button id="camera-repeat" class="button button-secondary" type="button" hidden>Ulangi</button><button id="camera-send" class="button button-primary" type="button" hidden>Kirim Clock-in</button></div></div>`;
      document.body.append(dlg);
    }
    dlg.showModal();
    try {
      state.stream = await navigator.mediaDevices.getUserMedia({ video:{ facingMode:"user" }, audio:false });
      dlg.querySelector("#camera-video").srcObject = state.stream;
    } catch { toast("Izin kamera ditolak atau kamera tidak tersedia.", "error"); dlg.close(); }
  }

  function openDetail(record) {
    let dlg = document.querySelector("#detail-dialog");
    if (!dlg) { dlg=document.createElement("dialog"); dlg.id="detail-dialog"; dlg.className="glass-dialog"; document.body.append(dlg); }
    const url=photoUrl(record.foto_bukti);
    dlg.innerHTML=`<div class="dialog-card detail-card"><button class="icon-button dialog-close" type="button" data-action="close-modal">${icon("close")}</button><div class="eyebrow">DETAIL ABSENSI</div><h2>${formatDate(record.tanggal)}</h2>${url ? `<img class="detail-photo" src="${escapeHtml(url)}" alt="Foto bukti">` : ""}
      <dl><dt>Lokasi kerja</dt><dd>${escapeHtml(record.lokasi_kerja || "-")}</dd><dt>Alasan</dt><dd>${escapeHtml(record.alasan || "-")}</dd><dt>Catatan</dt><dd>${escapeHtml(record.catatan || "-")}</dd></dl></div>`;
    dlg.showModal();
  }

  function openUserModal(user) {
    let dlg=document.querySelector("#user-dialog");
    if(!dlg){dlg=document.createElement("dialog");dlg.id="user-dialog";dlg.className="glass-dialog";document.body.append(dlg);}
    dlg.innerHTML=`<form class="dialog-card" id="user-form"><button class="icon-button dialog-close" type="button" data-action="close-modal">${icon("close")}</button><div class="eyebrow">PENGELOLAAN AKUN</div><h2>${user?"Edit User":"Tambah User"}</h2><input type="hidden" name="id" value="${user?.id||""}"><label>Nama lengkap</label><input name="nama" value="${escapeHtml(user?.nama||"")}" required><label>Email</label><input name="email" type="email" value="${escapeHtml(user?.email||"")}" required><label>Password ${user?"(kosongkan jika tidak diubah)":"(wajib)"}</label><input name="password" type="password" ${user?"":"required"} minlength="6"><label>Role</label><select name="role"><option value="user" ${user?.role==="user"?"selected":""}>User</option><option value="admin" ${user?.role==="admin"?"selected":""}>Admin</option></select><label class="check-label"><input name="is_active" type="checkbox" ${user ? (user.is_active?"checked":"") : "checked"}> Akun aktif</label><div class="dialog-actions"><button class="button button-quiet" type="button" data-action="close-modal">Batal</button><button class="button button-primary" type="submit">Simpan</button></div></form>`;
    dlg.showModal();
  }

  app.addEventListener("click", async e => {
    const nav=e.target.closest("[data-page]");
    if(nav){ state.page=nav.dataset.page; stopCamera(); render(); if(state.page==="dashboard") loadDashboard(); if(state.page==="history") loadHistory(); if(state.page==="holidays") loadHolidays(); if(state.page==="admin-users") {await loadAdminUsers();render();} if(state.page==="admin-monitor") loadAdminMonitor(); if(state.page==="password") render(); return; }
    const action=e.target.closest("[data-action]");
    if(action){
      const a=action.dataset.action;
      if(a==="logout") logout(true);
      if(a==="open-izin"){document.querySelector("#izin-date").value=action.dataset.date;document.querySelector("#izin-form").reset();document.querySelector("#izin-date").value=action.dataset.date;document.querySelector("#izin-dialog").showModal();}
      if(a==="close-dialog") action.closest("dialog")?.close();
      if(a==="close-modal") action.closest("dialog")?.close();
      if(a==="open-camera") openCamera();
      if(a==="clock-out") clockOut(action);
      if(a==="delete-holiday") deleteHoliday(action);
      if(a==="detail") openDetail(JSON.parse(action.dataset.record));
      if(a==="add-user") openUserModal(null);
      if(a==="edit-user"){const u=state.adminUsers.find(x=>String(x.id)==action.dataset.id);openUserModal(u);}
      if(a==="delete-user") deleteUser(action);
      if(a==="export-excel") exportExcel(action);
    }
    const loc=e.target.closest("[data-location]");
    if(loc){const input=document.querySelector("#location-input"); if(input) input.value=loc.dataset.location;}
  });

  app.addEventListener("change", e => {
    if(e.target.id==="month-filter"){state.month=e.target.value||state.month;loadHistory();}
  });

  app.addEventListener("input", e => {
    if(e.target.id==="admin-q") { state.adminFilters.q=e.target.value; if(state.page==="admin-monitor") renderAdminMonitor(); }
  });
  app.addEventListener("change", e => {
    const map={ "admin-tanggal":"tanggal","admin-dari":"dari","admin-sampai":"sampai","admin-user":"user_id","admin-status":"status" };
    if(map[e.target.id]){state.adminFilters[map[e.target.id]]=e.target.value; if(state.page==="admin-monitor") loadAdminMonitor();}
  });
  app.addEventListener("click", e => {
    const period=e.target.closest("[data-filter-period]");
    if(period){state.adminFilters.periode=period.dataset.filterPeriod; if(state.adminFilters.status==="tidak_masuk" && state.adminFilters.periode==="semua") state.adminFilters.status=""; loadAdminMonitor();}
  });

  app.addEventListener("submit", async e => {
    e.preventDefault();
    const form=e.target;
    if(form.id==="auth-form"){
      const submit=form.querySelector("button");submit.disabled=true;
      try{
        const r=await AbsenAPI.json("/login","POST",Object.fromEntries(new FormData(form)));
        state.token=r.token;state.user=r.user;localStorage.setItem(AbsenAPI.TOKEN_KEY,r.token);localStorage.setItem("absen_pkl_user",JSON.stringify(r.user));toast(r.pesan||"Login berhasil.");await loadDashboard();
      }catch(error){toast(error.message,"error");submit.disabled=false;}
    } else if(form.id==="password-form"){
      try{const r=await api("/me/password",{method:"PUT",body:JSON.stringify(Object.fromEntries(new FormData(form)))});toast(r.pesan||"Password berhasil diubah.");form.reset();}catch(error){toast(error.message,"error");}
    } else if(form.id==="holiday-form"){
      try{const r=await api("/holidays",{method:"POST",body:JSON.stringify(Object.fromEntries(new FormData(form)))});toast(r.pesan||"Hari libur ditambahkan.");loadHolidays();}catch(error){toast(error.message,"error");}
    } else if(form.id==="sync-form"){
      const tahun=new FormData(form).get("tahun");try{const r=await api(`/holidays/sync?tahun=${encodeURIComponent(tahun)}`,{method:"POST"});toast(`${r.pesan} Ditambah ${r.total_ditambah}, dilewati ${r.total_dilewati}.`);loadHolidays();}catch(error){toast(error.message,"error");}
    } else if(form.id==="user-form"){
      await saveUser(form);
    }
  });

  document.querySelector("#izin-form").addEventListener("submit", async e=>{
    e.preventDefault();const form=e.target;
    try{const r=await api("/absen/izin",{method:"POST",body:JSON.stringify(Object.fromEntries(new FormData(form)))});toast(r.pesan||"Izin berhasil disimpan.");document.querySelector("#izin-dialog").close();loadDashboard();}catch(error){toast(error.message,"error");}
  });

  async function clockOut(action){
    action.disabled=true;
    const lokasi=document.querySelector("#location-input")?.value.trim();
    const catatan=document.querySelector("#daily-note")?.value.trim();
    try{const r=await api("/absen/clock-out",{method:"POST",body:JSON.stringify({lokasi_kerja:lokasi||"",catatan:catatan||""})});toast(r.pesan||"Clock-out berhasil.");loadDashboard();}catch(error){toast(error.message,"error");action.disabled=false;}
  }
  async function deleteHoliday(action){
    if(!confirm("Hapus tanggal libur ini?"))return;action.disabled=true;
    try{const r=await api(`/holidays/${encodeURIComponent(action.dataset.id)}`,{method:"DELETE"});toast(r.pesan||"Hari libur dihapus.");loadHolidays();}catch(error){toast(error.message,"error");action.disabled=false;}
  }
  async function deleteUser(action){
    if(!confirm("Hapus user ini? Data absensi lama tetap tersimpan."))return;action.disabled=true;
    try{const r=await api(`/admin/users/${encodeURIComponent(action.dataset.id)}`,{method:"DELETE"});toast(r.pesan||"User dihapus.");await loadAdminUsers();render();}catch(error){toast(error.message,"error");action.disabled=false;}
  }
  async function saveUser(form){
    const fd=new FormData(form);const id=fd.get("id");const body={nama:String(fd.get("nama")).trim(),email:String(fd.get("email")).trim(),role:fd.get("role"),is_active:fd.get("is_active")==="on"};
    const password=String(fd.get("password")||"").trim();if(password)body.password=password;
    try{const r=await api(id?`/admin/users/${encodeURIComponent(id)}`:"/admin/users",{method:id?"PUT":"POST",body:JSON.stringify(body)});toast(r.pesan||"User berhasil disimpan.");document.querySelector("#user-dialog")?.close();await loadAdminUsers();render();}catch(error){toast(error.message,"error");}
  }
  async function exportExcel(action){
    action.disabled=true;
    try{await AbsenAPI.download(`/admin/absen/export?${adminParams()}`);toast("File Excel sedang diunduh.");}catch(error){toast(error.message,"error");}
    action.disabled=false;
  }

  document.addEventListener("click", async e=>{
    const modalClose=e.target.closest("[data-action='close-modal']");
    if(modalClose){const dlg=modalClose.closest("dialog");if(dlg?.id==="camera-dialog")stopCamera();dlg?.close();return;}
    const dialogClose=e.target.closest("[data-action='close-dialog']");
    if(dialogClose){dialogClose.closest("dialog")?.close();return;}
    const capture=e.target.closest("#camera-capture");if(capture){
      const dlg=document.querySelector("#camera-dialog"),video=dlg.querySelector("#camera-video"),canvas=dlg.querySelector("#camera-canvas");
      canvas.width=video.videoWidth;canvas.height=video.videoHeight;
      const ctx=canvas.getContext("2d");
      ctx.drawImage(video,0,0,canvas.width,canvas.height);
      canvas.toBlob(async blob=>{
        if(!blob)return;
        dlg._selfie=blob;dlg.querySelector("#camera-video").hidden=true;canvas.hidden=false;
        dlg.querySelector("#camera-capture").hidden=true;dlg.querySelector("#camera-repeat").hidden=false;dlg.querySelector("#camera-send").hidden=false;
      },"image/jpeg",0.85);
      return;
    }
    const repeat=e.target.closest("#camera-repeat");if(repeat){const dlg=document.querySelector("#camera-dialog");dlg._selfie=null;dlg.querySelector("#camera-video").hidden=false;dlg.querySelector("#camera-canvas").hidden=true;dlg.querySelector("#camera-capture").hidden=false;repeat.hidden=true;dlg.querySelector("#camera-send").hidden=true;}
    const send=e.target.closest("#camera-send");if(send){
      const dlg=document.querySelector("#camera-dialog");if(!dlg._selfie)return;
      const reason=document.querySelector("#clock-reason")?.value.trim()||"";const now=new Date();const late=now.getHours()>8||(now.getHours()==8&&(now.getMinutes()>0||now.getSeconds()>0));if(late&&!reason){toast("Alasan keterlambatan wajib diisi.","error");dlg.close();return;}
      const fd=new FormData();fd.append("foto",dlg._selfie,"selfie.jpg");fd.append("lokasi_kerja",document.querySelector("#location-input")?.value.trim()||"");fd.append("catatan",document.querySelector("#daily-note")?.value.trim()||"");fd.append("alasan",reason);send.disabled=true;
      try{const r=await api("/absen/clock-in",{method:"POST",body:fd});toast(r.pesan||"Clock-in berhasil.");stopCamera();dlg.close();loadDashboard();}catch(error){toast(error.message,"error");send.disabled=false;}
    }
  });

  document.addEventListener("submit", async e=>{
    if(e.target.id==="user-form"){
      e.preventDefault();
      await saveUser(e.target);
    }
  });
  document.addEventListener("close", e=>{
    if(e.target?.id==="camera-dialog") stopCamera();
  }, true);

  async function init(){
    if(!state.token)return render();
    try{const r=await api("/me");state.user=r.user||r;}catch(error){if(error.status===401){logout(false,"Sesi berakhir.");return;}toast(error.message,"error");}
    render();loadDashboard();
  }
  setInterval(()=>{const el=document.querySelector("#clock-time");if(el)el.textContent=new Intl.DateTimeFormat("id-ID",{hour:"2-digit",minute:"2-digit",second:"2-digit",hour12:false}).format(new Date());},1000);
  init();
})();
