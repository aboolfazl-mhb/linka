(() => {
  const I18N = {
    fa: {
      login_sub: 'کنترل پنل شبکه، VPN و Mesh',
      username: 'نام کاربری',
      password: 'رمز عبور',
      sign_in: 'ورود به پنل',
      nav_dashboard: 'داشبورد',
      nav_vpn: 'سرورهای VPN',
      nav_subs: 'اشتراک‌ها',
      nav_routing: 'مسیریابی',
      nav_access: 'Access Server',
      nav_mesh: 'شبکه Mesh',
      nav_sites: 'وب‌سایت داخلی',
      sites_desc: 'میزبانی خودکار وب‌سایت روی IP داخلی با وب‌سرور، فایل‌منیجر و ثبت خودکار VIP',
      new_site: '+ وب‌سایت جدید',
      empty_sites: 'هنوز هیچ وب‌سایت داخلی ایجاد نشده است.',
      nav_topology: 'گراف شبکه',
      nav_insights: 'ترافیک برنامه‌ها',
      add_vip: '+ افزودن VIP',
      node_inspector: 'جزئیات گره',
      node_inspector_sub: 'روی هر گره در گراف کلیک کنید',
      nav_logs: 'لاگ سرویس',
      nav_opsec: 'OPSEC و ممیزی',
      nav_settings: 'تنظیمات',
      panic_btn: 'قطع اضطراری',
      opsec_posture: 'امتیاز و وضعیت OPSEC',
      opsec_posture_sub: 'ارزیابی امنیتی رمزنگاری، مجوز فایل‌ها، IPv6 و نشست‌ها',
      revoke_all: 'لغو همه نشست‌ها',
      audit_trail: 'گزارش ممیزی امنیتی (Audit Log)',
      access_desc: 'مدیریت سرورهای OpenVPN و WireGuard و کلاینت‌های اختصاصی',
      mesh_desc: 'شبکه‌های خصوصی WireGuard Mesh همتا‌به‌همتا',
      new_server: '+ سرور جدید',
      new_mesh: '+ شبکه Mesh جدید',
      import_btn: 'ایمپورت',
      conn_status: 'وضعیت اتصال',
      uptime: 'آپتایم:',
      tcp_ping: 'پینگ:',
      quality: 'کیفیت:',
      system_tun: 'تونل سیستمی (TUN)',
      smart_mode: 'حالت هوشمند (Smart)',
      disconnect: 'قطع اتصال',
      choose_server: 'انتخاب سرور',
      live_traffic: 'ترافیک زنده',
      live_traffic_sub: 'پایش لحظه‌ای پروکسی محلی',
      weekly_traffic: 'مصرف ۷ روز اخیر',
      weekly_traffic_sub: 'مجموع دانلود و آپلود روزانه',
      network_identity: 'هویت شبکه (IP)',
      network_identity_sub: 'مسیر سیستم و خروجی پروکسی',
      reveal: 'نمایش',
      hide: 'مخفی',
      refresh: 'بروزرسانی',
      system_doctor: 'عیب‌یابی سیستم (Doctor)',
      system_doctor_sub: 'بررسی موتور، DNS و سرویس‌ها',
      run_check: 'اجرای بررسی',
      loading: 'در حال بارگذاری…',
      cat_all: 'همه',
      cat_proxy: 'پروکسی',
      cat_other: 'سایر',
      cat_starred: 'منتخب',
      search_ph: 'جستجو...',
      sort_ping: 'مرتب‌سازی پینگ',
      ping_all: 'تست پینگ همه',
      col_profile: 'پروفایل',
      col_proto: 'پروتکل',
      col_ping: 'پینگ TCP',
      col_score: 'امتیاز',
      col_actions: 'عملیات',
      col_status: 'وضعیت',
      col_traffic: 'ترافیک',
      col_scope: 'کاربر / اپ / پیر',
      routing_desc: 'مدیریت IPهای مجازی (VIP) و شنونده‌های اختصاصی روی پورت 17890',
      assign_all: 'تخصیص خودکار همه',
      web_security: 'امنیت پنل وب',
      web_security_sub: 'تغییر نام کاربری و رمز عبور ورود به پنل',
      new_username: 'نام کاربری',
      cur_password: 'رمز عبور فعلی',
      new_password: 'رمز عبور جدید (حداقل ۶ کاراکتر)',
      save_password: 'ذخیره رمز جدید',
      about_system: 'اطلاعات سیستم',
      import_title: 'ایمپورت پروفایل یا اشتراک',
      imp_name: 'نام پروفایل یا گروه',
      imp_source: 'لینک (VLESS/VMess/Trojan/SS)، آدرس اشتراک یا JSON',
      cancel: 'انصراف',
      online: 'متصل',
      offline: 'آفلاین',
      connect: 'اتصال',
      connected: 'متصل',
      test: 'تست',
      empty_profiles: 'هیچ پروفایلی یافت نشد.',
      empty_subs: 'هیچ اشتراکی ثبت نشده است.',
      empty_routes: 'هیچ مسیر VIP تعریف نشده است.',
      empty_access: 'هیچ سرور Access تعریف نشده است.',
      empty_mesh: 'هیچ شبکه Mesh ایجاد نشده است.',
    },
    en: {
      login_sub: 'Network, VPN & Mesh Control Panel',
      username: 'Username',
      password: 'Password',
      sign_in: 'Sign in',
      nav_dashboard: 'Dashboard',
      nav_vpn: 'VPN Profiles',
      nav_subs: 'Subscriptions',
      nav_routing: 'Routing',
      nav_access: 'Access Server',
      nav_mesh: 'Mesh Networks',
      nav_sites: 'Web Hosting',
      sites_desc: 'Auto-managed internal websites with built-in HTTP server, IP allocation & file manager',
      new_site: '+ New Website',
      empty_sites: 'No internal websites hosted yet.',
      nav_topology: 'Network Graph',
      nav_insights: 'App Insights',
      add_vip: '+ Add VIP',
      node_inspector: 'Node Inspector',
      node_inspector_sub: 'Click any node in the graph',
      nav_logs: 'Service Logs',
      nav_opsec: 'OPSEC & Audit',
      nav_settings: 'Settings',
      panic_btn: 'Panic Stop',
      opsec_posture: 'OPSEC Posture & Score',
      opsec_posture_sub: 'TLS transport, 0600 secret perms, IPv6 & session guard',
      revoke_all: 'Revoke All Sessions',
      audit_trail: 'Security Audit Log',
      access_desc: 'Manage OpenVPN & WireGuard access servers and client reservations',
      mesh_desc: 'Encrypted peer-to-peer WireGuard Mesh overlay networks',
      new_server: '+ New Server',
      new_mesh: '+ New Mesh',
      import_btn: 'Import',
      conn_status: 'Connection',
      uptime: 'Uptime:',
      tcp_ping: 'Ping:',
      quality: 'Quality:',
      system_tun: 'System Tunnel (TUN)',
      smart_mode: 'Smart Auto-Switch',
      disconnect: 'Disconnect',
      choose_server: 'Choose Server',
      live_traffic: 'Live Throughput',
      live_traffic_sub: 'Real-time local proxy counters',
      weekly_traffic: 'Last 7 Days',
      weekly_traffic_sub: 'Daily combined download & upload',
      network_identity: 'Network Identity',
      network_identity_sub: 'System route & proxy exit IP',
      reveal: 'Reveal',
      hide: 'Mask',
      refresh: 'Refresh',
      system_doctor: 'System Doctor',
      system_doctor_sub: 'Engine, DNS & service health',
      run_check: 'Run Check',
      loading: 'Loading…',
      cat_all: 'All',
      cat_proxy: 'Proxies',
      cat_other: 'Other',
      cat_starred: 'Favorites',
      search_ph: 'Search…',
      sort_ping: 'Sort by Ping',
      ping_all: 'Ping All',
      col_profile: 'Profile',
      col_proto: 'Protocol',
      col_ping: 'TCP Ping',
      col_score: 'Score',
      col_actions: 'Actions',
      col_status: 'Status',
      col_traffic: 'Traffic',
      col_scope: 'User / App / Peer',
      routing_desc: 'Virtual IP (VIP) listeners on :17890 with per-app/user routing',
      assign_all: 'Assign All',
      web_security: 'Web Panel Security',
      web_security_sub: 'Update login username and password',
      new_username: 'Username',
      cur_password: 'Current Password',
      new_password: 'New Password (min 6 chars)',
      save_password: 'Save Credentials',
      about_system: 'System Information',
      import_title: 'Import Profile or Subscription',
      imp_name: 'Profile or Group Name',
      imp_source: 'Link (VLESS/VMess/Trojan/SS), Subscription URL, or JSON',
      cancel: 'Cancel',
      online: 'Connected',
      offline: 'Offline',
      connect: 'Connect',
      connected: 'Active',
      test: 'Test',
      empty_profiles: 'No profiles found.',
      empty_subs: 'No subscriptions configured.',
      empty_routes: 'No virtual IP routes configured.',
      empty_access: 'No Access Servers configured.',
      empty_mesh: 'No Mesh networks created yet.',
    }
  };

  const state = {
    lang: localStorage.getItem('linka_lang') || 'fa',
    theme: localStorage.getItem('linka_theme') || 'dark',
    page: 'dashboard',
    user: '',
    csrf: '',
    version: '1.28.5',
    revealIP: false,
    cat: 'all',
    search: '',
    sortPing: false,
    logLvl: 'ALL',
    profiles: [],
    logs: [],
    sse: null,
    pollTimer: null,
    overview: null,
  };

  const $ = (id) => document.getElementById(id);
  const t = (k) => (I18N[state.lang] && I18N[state.lang][k]) || k;

  function esc(s) {
    return String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  function fmtBytes(n) {
    let v = Number(n || 0);
    const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB'];
    let i = 0;
    while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
    return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
  }

  function maskIP(ip) {
    if (!ip) return '—';
    if (state.revealIP) return ip;
    if (ip.includes(':')) return ip.split(':')[0] + ':…';
    const p = ip.split('.');
    return p.length === 4 ? `${p[0]}.***.***.${p[3]}` : ip;
  }

  function toast(msg, type = 'ok') {
    const el = document.createElement('div');
    el.className = `toast ${type}`;
    el.textContent = msg;
    $('toast-root').appendChild(el);
    setTimeout(() => el.remove(), 3800);
  }

  async function api(url, opts = {}) {
    const headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
    if (opts.method && opts.method.toUpperCase() !== 'GET' && state.csrf) {
      headers['X-Linka-CSRF'] = state.csrf;
    }
    const res = await fetch(url, {
      credentials: 'same-origin',
      ...opts,
      headers,
    });
    const data = await res.json().catch(() => ({}));
    if (res.status === 401 && !url.includes('/api/auth/')) {
      showAuth();
      throw new Error('Unauthorized');
    }
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
    return data;
  }

  function applyPrefs() {
    document.documentElement.setAttribute('data-theme', state.theme);
    document.documentElement.setAttribute('lang', state.lang);
    document.documentElement.setAttribute('dir', state.lang === 'fa' ? 'rtl' : 'ltr');
    $('lang-toggle').textContent = state.lang === 'fa' ? 'EN' : 'FA';
    $('auth-lang-btn').textContent = state.lang === 'fa' ? 'EN' : 'FA';
    document.querySelectorAll('[data-i18n]').forEach((el) => {
      el.textContent = t(el.dataset.i18n);
    });
    document.querySelectorAll('[data-i18n-ph]').forEach((el) => {
      el.placeholder = t(el.dataset.i18nPh);
    });
    $('btn-ip-mask').textContent = state.revealIP ? t('hide') : t('reveal');
  }

  function stopStream() {
    if (state.sse) { state.sse.close(); state.sse = null; }
    if (state.pollTimer) { clearInterval(state.pollTimer); state.pollTimer = null; }
  }

  function startStream() {
    stopStream();
    if (typeof EventSource !== 'undefined') {
      const es = new EventSource('/api/stream');
      es.addEventListener('overview', (ev) => {
        try { applyOverview(JSON.parse(ev.data)); } catch (_) {}
      });
      es.addEventListener('auth_expired', () => {
        toast('Session expired', 'err');
        showAuth();
      });
      state.sse = es;
    }
    state.pollTimer = setInterval(() => {
      if (state.page === 'logs') loadLogs();
      if (state.page === 'opsec') loadOpsec();
    }, 4000);
  }

  function showAuth() {
    stopStream();
    state.csrf = '';
    $('app-shell').classList.add('hidden');
    $('auth-screen').classList.remove('hidden');
  }

  function showApp() {
    $('auth-screen').classList.add('hidden');
    $('app-shell').classList.remove('hidden');
    $('set-user').value = state.user;
    refreshAll();
    startStream();
  }

  function switchPage(page) {
    state.page = page;
    document.querySelectorAll('.nav-item').forEach((b) => b.classList.toggle('active', b.dataset.page === page));
    document.querySelectorAll('.page').forEach((s) => s.classList.toggle('active', s.id === `page-${page}`));
    const activeNav = document.querySelector(`.nav-item[data-page="${page}"] span`);
    if (activeNav) $('page-title').textContent = activeNav.textContent;
    closeDrawer();
    if (page === 'dashboard') { loadOverview(); }
    if (page === 'profiles') { loadProfiles(); loadChains(); loadBenchmark(); startProfilesLiveTimer(); } else { stopProfilesLiveTimer(); }
    if (page === 'subscriptions') loadSubs();
    if (page === 'routing') { loadRouting(); loadSplit(); }
    if (page === 'access') { loadAccess(); loadReality(); loadPlans(); }
    if (page === 'fleet') loadFleet();
    if (page === 'mesh') loadMesh();
    if (page === 'sites') loadSites();
    if (page === 'docker') loadDocker();
    if (page === 'dns') loadDNS();
    if (page === 'firewall') { loadFirewall(); loadIDS(); loadHoneypot(); }
    if (page === 'uptime') loadUptime();
    if (page === 'tor') loadTor();
    if (page === 'topology') { loadTopology(); loadGeoMap(); syncTopoLiveTimer(); } else { stopTopoLiveTimer(); }
    if (page === 'insights') { loadInsights(); loadLiveConnections(); }
    if (page === 'logs') loadLogs();
    if (page === 'opsec') { loadOpsec(); loadLeaks(); loadAnon(); loadDecoy(); loadVault(); loadAntiDPI(); }
    if (page === 'settings') { renderSettingsInfo(); load2FAAndKeys(); loadAlerts(); loadTGBot(); loadBackups(); }
  }

  function renderSparklineSVG(down, up) {
    const w = 440, h = 92;
    if (down.length === 0 && up.length === 0) {
      down = [0, 0];
      up = [0, 0];
    } else if (down.length === 1) {
      down = [down[0], down[0]];
      up = [up[0] || 0, up[0] || 0];
    }
    const peak = Math.max(1024, ...down, ...up);
    const poly = (arr) => arr.map((v, i) => {
      const x = (i / (arr.length - 1)) * w;
      const y = h - 6 - (Math.max(0, v) / peak) * (h - 14);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    }).join(' ');
    const dLine = poly(down);
    const uLine = poly(up);
    const dArea = `0,${h} ${dLine} ${w},${h}`;
    return `<svg viewBox="0 0 ${w} ${h}" preserveAspectRatio="none">
      <defs>
        <linearGradient id="gDown" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="var(--accent)" stop-opacity="0.28"/>
          <stop offset="100%" stop-color="var(--accent)" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <polygon points="${dArea}" fill="url(#gDown)" />
      <polyline points="${dLine}" fill="none" stroke="var(--accent)" stroke-width="2" />
      <polyline points="${uLine}" fill="none" stroke="var(--secondary)" stroke-width="1.6" stroke-dasharray="4 3" />
    </svg>`;
  }

  function applyOverview(d) {
    state.overview = d;
    const on = d.state === 'active';
    $('sidebar-ver').textContent = 'v' + d.version;
    $('side-engine').textContent = 'sing-box ' + d.engine;
    $('side-dot').className = `status-dot ${on ? 'on' : 'off'}`;
    $('side-state').textContent = on ? t('online') : t('offline');
    $('hero-dot').className = `status-dot ${on ? 'on' : 'off'}`;
    $('top-status-pill').className = `pill ${on ? 'pill-ok' : 'pill-muted'}`;
    $('top-status-text').textContent = on ? `${t('online')} · ${d.active}` : t('offline');

    $('hero-profile').textContent = on ? (d.active_title || d.active) : t('offline');
    $('hero-proto').textContent = d.active_kind || '—';
    $('hero-since').textContent = d.since || '—';
    $('hero-ping').textContent = d.active_ping || '—';
    $('hero-quality').textContent = d.health_checks > 0 ? `${d.health_score}/100 (${d.health_rate}%)` : '—';
    $('toggle-tun').checked = !!d.tun;
    $('toggle-smart').checked = !!d.smart;
    $('btn-hero-disconnect').classList.toggle('hidden', !on);

    // Sync 1-Click Final Exit Mode Switcher
    const em = d.exit_mode || 'direct';
    const grid = $('exit-mode-grid');
    if (grid) {
      grid.querySelectorAll('.exit-card').forEach((c) => c.classList.toggle('active', c.dataset.exitMode === em));
    }
    const sel = $('exit-vpn-select');
    if (sel && Array.isArray(d.vpn_profiles)) {
      const curVal = sel.value;
      const desired = (d.active && d.active !== 'tor-exit' && d.active !== '—') ? d.active : curVal;
      sel.innerHTML = d.vpn_profiles.length
        ? d.vpn_profiles.map((p) => `<option value="${esc(p.name)}" ${p.name === desired ? 'selected' : ''}>${esc(p.title)}</option>`).join('')
        : `<option value="">No VPN profiles</option>`;
    }
    const chainEl = $('exit-live-chain');
    const portEl = $('exit-live-port');
    if (chainEl && portEl) {
      const ac = d.active_chain;
      if (ac && Array.isArray(ac.hops) && ac.hops.length >= 2) {
        const hopsStr = ac.hops.join('  ──▶  ');
        if (em === 'vpn_tor') {
          const tip = d.tor_exit_ip ? ` (${d.tor_exit_ip})` : ` (Bootstrap ${d.tor_bootstrap || 0}%)`;
          chainEl.textContent = `مسیر زنجیره‌ای: شما  ──▶  ${hopsStr}  ──▶  🧅 Tor${tip}  ──▶  اینترنت`;
          portEl.textContent = 'Tor SOCKS5: 127.0.0.1:9050';
        } else {
          chainEl.textContent = `مسیر زنجیره‌ای: شما  ──▶  ${hopsStr}  ──▶  اینترنت`;
          portEl.textContent = 'Chain Proxy: 127.0.0.1:17890';
        }
      } else if (em === 'direct') {
        chainEl.textContent = 'مسیر فعلی: شما  ──▶  مستقیم (IP سرور)';
        portEl.textContent = 'Direct (No Proxy)';
      } else if (em === 'vpn') {
        chainEl.textContent = `مسیر فعلی: شما  ──▶  VPN (${d.active_title || d.active})  ──▶  اینترنت`;
        portEl.textContent = 'Proxy: 127.0.0.1:17890';
      } else if (em === 'tor') {
        const tip = d.tor_exit_ip ? ` (${d.tor_exit_ip})` : ` (Bootstrap ${d.tor_bootstrap || 0}%)`;
        chainEl.textContent = `مسیر فعلی: شما  ──▶  شبکه Tor (3-Hop)${tip}  ──▶  اینترنت`;
        portEl.textContent = 'Proxy: 127.0.0.1:17890 → Tor :9050';
      } else if (em === 'vpn_tor') {
        const tip = d.tor_exit_ip ? ` (${d.tor_exit_ip})` : ` (Bootstrap ${d.tor_bootstrap || 0}%)`;
        chainEl.textContent = `مسیر فعلی: شما  ──▶  VPN (${d.active_title || d.active})  ──▶  Tor${tip}  ──▶  اینترنت`;
        portEl.textContent = 'Tor SOCKS5: 127.0.0.1:9050';
      }
    }

    const rotPill = $('exit-tor-rot-pill');
    if (rotPill) {
      if (d.tor_running && d.tor_auto_rotate) {
        const rem = Number(d.tor_next_rotate_in || 0);
        const mm = Math.floor(rem / 60), ss = rem % 60;
        const tStr = mm > 0 ? `${mm}m ${ss}s` : `${ss}s`;
        rotPill.textContent = `↻ IP جدید تور تا ${tStr}`;
        rotPill.classList.remove('hidden');
      } else {
        rotPill.classList.add('hidden');
      }
    }

    $('tot-down').textContent = fmtBytes(d.total_down);
    $('tot-up').textContent = fmtBytes(d.total_up);
    const ds = d.down_series || [], us = d.up_series || [];
    const curDown = ds.length ? ds[ds.length - 1] : (d.host_down_bps || 0);
    const curUp = us.length ? us[us.length - 1] : (d.host_up_bps || 0);
    $('rate-down').textContent = fmtBytes(curDown) + '/s';
    $('rate-up').textContent = fmtBytes(curUp) + '/s';
    $('live-chart').innerHTML = renderSparklineSVG(ds, us);

    const days = d.days7 || [];
    const maxDay = Math.max(1, ...days.map((x) => x.total));
    $('days-chart').innerHTML = days.map((x) => {
      const pct = Math.min(100, (x.total / maxDay) * 100);
      return `<div class="bar-row">
        <span class="muted mono">${esc(x.label)}</span>
        <div class="bar-track"><div class="bar-fill" style="width:${pct.toFixed(1)}%"></div></div>
        <span class="mono" dir="ltr" style="text-align:end">${fmtBytes(x.total)}</span>
      </div>`;
    }).join('');

    const c = d.counts || {};
    $('badge-profiles').textContent = c.profiles ?? 0;
    $('badge-subs').textContent = c.subscriptions ?? 0;
    $('badge-routes').textContent = c.routes ?? 0;
    $('badge-access').textContent = c.access ?? 0;
    $('badge-mesh').textContent = c.mesh ?? 0;
    if ($('badge-sites')) $('badge-sites').textContent = c.sites ?? 0;
    if (state.page === 'settings') renderSettingsInfo();
  }

  async function loadOverview() {
    try {
      const d = await api('/api/overview');
      applyOverview(d);
    } catch (e) {
      if (e.message !== 'Unauthorized') console.error(e);
    }
  }

  async function loadIdentity(force = false) {
    try {
      const d = await api('/api/identity' + (force ? '?force=1' : ''));
      const sys = d.system || {}, prx = d.proxy || {};
      const geo = [sys.Country, sys.City].filter(Boolean).join(' · ') || '—';
      const pGeo = [prx.Country, prx.City].filter(Boolean).join(' · ') || '—';
      $('identity-body').innerHTML = `
        <div class="kv-row"><span class="muted">System IP</span><span class="mono" dir="ltr">${esc(maskIP(sys.IP))}</span></div>
        <div class="kv-row"><span class="muted">Proxy Exit IP</span><span class="mono c-info" dir="ltr">${d.active ? esc(maskIP(prx.IP)) : 'Off'}</span></div>
        <div class="kv-row"><span class="muted">Location</span><span>${esc(geo)}</span></div>
        <div class="kv-row"><span class="muted">ISP / Org</span><span class="subtle">${esc(sys.Org || '—')}</span></div>
        ${d.active && prx.IP ? `<div class="kv-row"><span class="muted">Proxy Geo</span><span>${esc(pGeo)}</span></div>` : ''}
      `;
    } catch (e) {
      $('identity-body').innerHTML = `<div class="c-err small">${esc(e.message)}</div>`;
    }
  }

  async function loadDoctor() {
    $('doctor-body').innerHTML = `<div class="muted small">${t('loading')}</div>`;
    try {
      const d = await api('/api/doctor');
      $('doctor-body').innerHTML = (d.checks || []).map((c) => {
        const cls = c.status === 'ok' ? 'pill-ok' : c.status === 'fail' ? 'pill-err' : c.status === 'warn' ? 'pill-warn' : 'pill-muted';
        const txt = c.status === 'ok' ? 'OK' : c.status === 'fail' ? 'FAIL' : c.status === 'warn' ? 'WARN' : 'INFO';
        return `<div class="check-row">
          <span>${esc(c.label)}</span>
          <span class="pill ${cls}">${txt}</span>
        </div>`;
      }).join('');
    } catch (e) {
      $('doctor-body').innerHTML = `<div class="c-err small">${esc(e.message)}</div>`;
    }
  }

  let profilesLiveTimer = null;
  function stopProfilesLiveTimer() {
    if (profilesLiveTimer) { clearInterval(profilesLiveTimer); profilesLiveTimer = null; }
  }
  function startProfilesLiveTimer() {
    stopProfilesLiveTimer();
    profilesLiveTimer = setInterval(() => {
      if (state.page === 'profiles') { loadProfiles(); loadChains(); }
    }, 15000);
  }

  async function loadProfiles() {
    try {
      const d = await api('/api/profiles');
      state.profiles = d.profiles || [];
      if ($('toggle-auto-ping') && typeof d.auto_ping === 'boolean') {
        $('toggle-auto-ping').checked = d.auto_ping;
      }
      if ($('auto-ping-status')) {
        if (d.ping_scanning) {
          $('auto-ping-status').textContent = 'در حال پینگ…';
        } else if (d.auto_ping) {
          $('auto-ping-status').textContent = d.last_ping_at ? `پینگ خودکار · ${d.last_ping_at}` : 'پینگ خودکار: فعال';
        } else {
          $('auto-ping-status').textContent = 'پینگ خودکار: خاموش';
        }
      }
      renderProfiles();
    } catch (e) {
      toast(e.message, 'err');
    }
  }

  function renderProfiles() {
    let list = [...state.profiles];
    if (state.cat === 'starred') list = list.filter((p) => p.starred);
    else if (state.cat !== 'all') list = list.filter((p) => p.category === state.cat);
    if (state.search) {
      const q = state.search.toLowerCase();
      list = list.filter((p) => (p.name + ' ' + p.title + ' ' + p.country + ' ' + p.kind).toLowerCase().includes(q));
    }
    if (state.sortPing) {
      list.sort((a, b) => (a.ping_ms < 0 ? 1e9 : a.ping_ms) - (b.ping_ms < 0 ? 1e9 : b.ping_ms));
    }
    if (!list.length) {
      $('profiles-tbody').innerHTML = `<tr><td colspan="5" class="muted" style="text-align:center;padding:28px">${t('empty_profiles')}</td></tr>`;
      return;
    }
    $('profiles-tbody').innerHTML = list.map((p) => {
      const sig = p.ping_ms < 0 ? '' : p.ping_ms < 100 ? 'g4' : p.ping_ms < 150 ? 'g3' : p.ping_ms < 220 ? 'g2' : 'g1';
      const scoreCls = !p.tested ? 'muted' : p.score >= 80 ? 'c-ok' : p.score >= 50 ? 'c-warn' : 'c-err';
      return `<tr class="${p.active ? 'is-active' : ''}">
        <td>
          <div style="display:flex;align-items:center;gap:8px">
            <span class="status-dot ${p.active ? 'on' : 'off'}"></span>
            <div>
              <div style="font-weight:600">${p.country ? `<span class="tag mono" style="margin-inline-end:6px">${esc(p.country)}</span>` : ''}${esc(p.title || p.name)}</div>
              <div class="mono muted small" dir="ltr">${esc(p.name)}</div>
            </div>
          </div>
        </td>
        <td><span class="tag mono">${esc(p.kind)}</span></td>
        <td class="mono" dir="ltr">
          <span class="sig-bars ${sig}"><i></i><i></i><i></i><i></i></span>
          <span>${esc(p.ping || '—')}</span>
        </td>
        <td class="mono ${scoreCls}">${p.tested ? `${p.score}/100` : '—'}</td>
        <td class="col-actions">
          <div class="row-actions">
            <button class="icon-btn ${p.starred ? 'starred' : ''}" data-act="star" data-name="${esc(p.name)}" title="Favorite">★</button>
            <button class="btn btn-secondary btn-xs" data-act="test" data-name="${esc(p.name)}">${t('test')}</button>
            ${p.active
              ? `<button class="btn btn-danger btn-xs" data-act="disconnect">${t('disconnect')}</button>`
              : `<button class="btn btn-primary btn-xs" data-act="connect" data-name="${esc(p.name)}">${t('connect')}</button>`}
          </div>
        </td>
      </tr>`;
    }).join('');
  }

  async function loadSubs() {
    try {
      const d = await api('/api/subscriptions');
      const list = d.subscriptions || [];
      if (!list.length) {
        $('subs-list').innerHTML = `<div class="empty-state">${t('empty_subs')}</div>`;
        return;
      }
      $('subs-list').innerHTML = list.map((f) => {
        const pct = f.total > 0 ? Math.min(100, (f.used / f.total) * 100) : 0;
        return `<div class="panel">
          <div class="panel-head">
            <div>
              <h3 class="panel-title">${esc(f.name)}</h3>
              <p class="panel-sub mono">${esc(f.key)} · ${f.count} servers</p>
            </div>
            <button class="btn btn-secondary btn-xs" data-sub-upd="${esc(f.key)}">${t('refresh')}</button>
          </div>
          <div class="kv-list">
            <div class="kv-row"><span class="muted">Quota</span><span class="mono">${esc(f.quota)}</span></div>
            <div class="kv-row"><span class="muted">Expires</span><span class="mono">${esc(f.expiry)}</span></div>
            <div class="kv-row"><span class="muted">Updated</span><span class="mono">${esc(f.updated || 'Legacy')}</span></div>
          </div>
          ${f.total > 0 ? `<div class="bar-track"><div class="bar-fill" style="width:${pct.toFixed(1)}%"></div></div>` : ''}
        </div>`;
      }).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  async function loadRouting() {
    try {
      const d = await api('/api/routing');
      const list = d.routes || [];
      if (!list.length) {
        $('routing-tbody').innerHTML = `<tr><td colspan="6" class="muted" style="text-align:center;padding:28px">${t('empty_routes')}</td></tr>`;
        return;
      }
      $('routing-tbody').innerHTML = list.map((r) => {
        const cls = r.state === 'UP' ? 'pill-ok' : r.state === 'CHECK' ? 'pill-warn' : 'pill-muted';
        const scope = [r.user && `user:${r.user}`, r.app && `app:${r.app}`, r.peer && `peer:${r.peer}`].filter(Boolean).join(' · ') || '—';
        return `<tr>
          <td class="mono c-info" dir="ltr">${esc(r.listener)}</td>
          <td class="mono">${esc(r.profile)}</td>
          <td><span class="pill ${cls}">${esc(r.state)}</span></td>
          <td class="mono small" dir="ltr">${esc(r.traffic)}</td>
          <td class="mono small muted" dir="ltr">${esc(scope)}</td>
          <td class="col-actions">
            <div class="row-actions">
              <button class="btn btn-secondary btn-xs" data-route-test="${esc(r.profile)}">${t('test')}</button>
              <button class="btn btn-secondary btn-xs" data-route-edit="${esc(r.profile)}" data-route-ip="${esc(r.ip)}">Edit</button>
              <button class="btn btn-danger btn-xs" data-route-rm="${esc(r.profile)}">×</button>
            </div>
          </td>
        </tr>`;
      }).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  let accessCache = [];
  let exitOptionsCache = [];

  async function loadAccess() {
    try {
      const [d, ex] = await Promise.all([api('/api/access'), api('/api/access/exits').catch(() => ({ exits: [] }))]);
      accessCache = d.servers || [];
      exitOptionsCache = ex.exits || [];
      if (!accessCache.length) {
        $('access-list').innerHTML = `<div class="empty-state">${t('empty_access')}</div>`;
        return;
      }
      $('access-list').innerHTML = accessCache.map((s) => {
        const capPct = s.capacity > 0 ? Math.min(100, (s.reserved / s.capacity) * 100) : 0;
        return `
        <div class="panel">
          <div class="panel-head">
            <div>
              <h3 class="panel-title">${esc(s.name)} <span class="tag mono">${esc(s.protocol)}</span></h3>
              <p class="panel-sub mono" dir="ltr">${esc(s.subnet)} · :${s.port} · ${s.reserved}/${s.capacity} reserved</p>
            </div>
            <div class="row-actions">
              <span class="pill ${s.live ? 'pill-ok' : 'pill-muted'}"><span class="dot"></span>${s.live ? 'LISTENING' : 'STOPPED'}</span>
              <button class="btn ${s.live ? 'btn-secondary' : 'btn-primary'} btn-xs" data-acc-toggle="${s.id}" data-start="${!s.live}">${s.live ? 'Stop' : 'Start'}</button>
              <button class="btn btn-secondary btn-xs" data-acc-add-client="${s.id}">+ Client</button>
              <button class="btn btn-danger btn-xs" data-acc-del="${s.id}" title="Delete Server">×</button>
            </div>
          </div>
          <div class="bar-track" style="height:5px"><div class="bar-fill" style="width:${capPct.toFixed(1)}%"></div></div>
          ${s.clients.length ? `
          <div class="table-wrap">
            <table class="data-table">
              <thead><tr><th>Client</th><th>IP</th><th>Group / Owner</th><th>Exit</th><th>Limits</th><th class="col-actions">Actions</th></tr></thead>
              <tbody>${s.clients.map((c) => `<tr>
                <td><strong>${esc(c.name)}</strong> ${c.disabled ? '<span class="pill pill-err">OFF</span>' : ''}</td>
                <td class="mono c-info" dir="ltr">${esc(c.ip)}</td>
                <td class="small muted">${esc([c.group, c.owner].filter(Boolean).join(' · ') || '—')}</td>
                <td class="small">${esc(c.exit)}</td>
                <td class="mono small muted" dir="ltr">${esc(c.limits || 'Unlimited')}</td>
                <td class="col-actions">
                  <div class="row-actions">
                    <button class="btn btn-secondary btn-xs" data-cli-exp="${s.id}:${c.id}">Export / QR</button>
                    <button class="btn btn-secondary btn-xs" data-cli-cfg="${s.id}:${c.id}">Configure</button>
                  </div>
                </td>
              </tr>`).join('')}</tbody>
            </table>
          </div>` : `<div class="muted small">No clients reserved.</div>`}
          ${s.services && s.services.length ? `
          <div class="small muted" style="margin-top:4px">Web Services: ${s.services.map((ws) => `<span class="tag mono">${esc(ws.name)} (${esc(ws.vip)} → ${esc(ws.target)})</span>`).join(' ')}</div>` : ''}
        </div>
      `;
      }).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  async function loadMesh() {
    try {
      const d = await api('/api/mesh');
      const list = d.networks || [];
      if (!list.length) {
        $('mesh-list').innerHTML = `<div class="empty-state">${t('empty_mesh')}</div>`;
        return;
      }
      $('mesh-list').innerHTML = list.map((n) => `
        <div class="panel">
          <div class="panel-head">
            <div>
              <h3 class="panel-title">${esc(n.name)}</h3>
              <p class="panel-sub mono" dir="ltr">${esc(n.cidr)} · ${esc(n.id)}</p>
            </div>
          </div>
          ${n.description ? `<div class="subtle small">${esc(n.description)}</div>` : ''}
          <div class="kpi-strip">
            <div class="kpi-box"><div class="kpi-val c-info mono">${n.members}</div><div class="kpi-lbl">Members</div></div>
            <div class="kpi-box"><div class="kpi-val mono">${n.devices}</div><div class="kpi-lbl">Devices</div></div>
            <div class="kpi-box"><div class="kpi-val c-ok mono">${n.keys}</div><div class="kpi-lbl">Keys</div></div>
          </div>
        </div>
      `).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  async function loadLogs() {
    try {
      const d = await api('/api/logs');
      state.logs = d.lines || [];
      renderLogs();
    } catch (e) { console.error(e); }
  }

  function renderLogs() {
    const filtered = state.logs.filter((ln) => state.logLvl === 'ALL' || ln.toUpperCase().includes(state.logLvl));
    $('logs-box').innerHTML = filtered.length
      ? filtered.map((ln) => {
          const u = ln.toUpperCase();
          const cls = u.includes('ERROR') || u.includes('FATAL') ? 'log-err' : u.includes('WARN') ? 'log-warn' : u.includes('DEBUG') ? 'log-dbg' : u.includes('INFO') ? 'log-info' : '';
          return `<div class="${cls}">${esc(ln)}</div>`;
        }).join('')
      : `<span class="muted">No logs matching ${state.logLvl}.</span>`;
    $('logs-box').scrollTop = $('logs-box').scrollHeight;
  }

  async function loadOpsec() {
    try {
      const d = await api('/api/opsec/audit');
      const sc = d.score ?? 0;
      const scCls = sc >= 85 ? 'pill-ok' : sc >= 60 ? 'pill-warn' : 'pill-err';
      $('opsec-score-pill').className = `pill ${scCls} mono`;
      $('opsec-score-pill').textContent = `${sc} / 100`;
      $('opsec-checks').innerHTML = (d.checks || []).map((c) => {
        const cls = c.status === 'ok' ? 'pill-ok' : c.status === 'fail' ? 'pill-err' : 'pill-warn';
        return `<div class="check-row">
          <div>
            <div style="font-weight:600">${esc(c.title)}</div>
            <div class="small muted">${esc(c.detail)}</div>
          </div>
          <span class="pill ${cls}">${esc(c.status.toUpperCase())}</span>
        </div>`;
      }).join('');
      const evs = d.events || [];
      $('audit-list').innerHTML = evs.length ? evs.map((e) => {
        const cls = e.status === 'ok' ? 'pill-ok' : e.status === 'fail' ? 'pill-err' : 'pill-warn';
        const ts = e.at ? e.at.replace('T', ' ').slice(0, 19) : '';
        return `<div class="check-row">
          <div style="min-width:0">
            <div class="mono small" dir="ltr"><strong>${esc(e.action)}</strong> · ${esc(e.user || 'anon')} @ ${esc(e.ip)}</div>
            <div class="small muted">${esc(ts)} — ${esc(e.detail)}</div>
          </div>
          <span class="pill ${cls}">${esc(e.status)}</span>
        </div>`;
      }).join('') : `<div class="muted small">No audit events yet.</div>`;
    } catch (e) { toast(e.message, 'err'); }
  }

  function renderSettingsInfo() {
    const o = state.overview || {};
    $('settings-info').innerHTML = `
      <div class="kv-row"><span class="muted">LINKA Version</span><span class="mono">v${esc(o.version || state.version)}</span></div>
      <div class="kv-row"><span class="muted">Engine</span><span class="mono">sing-box ${esc(o.engine || '—')}</span></div>
      <div class="kv-row"><span class="muted">Transport</span><span class="pill ${o.tls ? 'pill-ok' : 'pill-warn'}">${o.tls ? 'HTTPS / ECDSA TLS' : 'HTTP'}</span></div>
      <div class="kv-row"><span class="muted">Active User</span><span class="mono">${esc(state.user)}</span></div>
      <div class="kv-row"><span class="muted">Local Proxy</span><span class="mono" dir="ltr">127.0.0.1:17890</span></div>
    `;
  }

  async function refreshAll() {
    await loadOverview();
    loadIdentity(false);
    loadDoctor();
  }

  function closeDrawer() {
    $('sidebar').classList.remove('open');
    $('drawer-backdrop').classList.add('hidden');
  }

  // Wire events
  $('login-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    $('login-error').classList.add('hidden');
    $('login-submit').disabled = true;
    try {
      const res = await api('/api/auth/login', {
        method: 'POST',
        body: JSON.stringify({
          username: $('login-user').value,
          password: $('login-pass').value,
          totp: $('login-totp') ? $('login-totp').value.trim() : '',
        }),
      });
      if (res.need_totp) {
        $('login-totp-wrap').classList.remove('hidden');
        $('login-totp').focus();
        return;
      }
      state.user = res.username;
      state.csrf = res.csrf || '';
      $('login-pass').value = '';
      if ($('login-totp')) $('login-totp').value = '';
      $('login-totp-wrap').classList.add('hidden');
      showApp();
    } catch (err) {
      $('login-error').textContent = err.message;
      $('login-error').classList.remove('hidden');
    } finally {
      $('login-submit').disabled = false;
    }
  });

  $('logout-btn').addEventListener('click', async () => {
    await api('/api/auth/logout', { method: 'POST' }).catch(() => {});
    showAuth();
  });

  document.querySelectorAll('.nav-item').forEach((btn) => {
    btn.addEventListener('click', () => switchPage(btn.dataset.page));
  });

  const toggleLang = () => {
    state.lang = state.lang === 'fa' ? 'en' : 'fa';
    localStorage.setItem('linka_lang', state.lang);
    applyPrefs();
    if (state.overview) loadOverview();
    if (state.page === 'profiles') renderProfiles();
  };
  const toggleTheme = () => {
    state.theme = state.theme === 'dark' ? 'light' : 'dark';
    localStorage.setItem('linka_theme', state.theme);
    applyPrefs();
  };
  $('lang-toggle').addEventListener('click', toggleLang);
  $('auth-lang-btn').addEventListener('click', toggleLang);
  $('theme-toggle').addEventListener('click', toggleTheme);
  $('auth-theme-btn').addEventListener('click', toggleTheme);

  $('menu-btn').addEventListener('click', () => {
    $('sidebar').classList.add('open');
    $('drawer-backdrop').classList.remove('hidden');
  });
  $('sidebar-close').addEventListener('click', closeDrawer);
  $('drawer-backdrop').addEventListener('click', closeDrawer);

  $('btn-hero-servers').addEventListener('click', () => switchPage('profiles'));
  $('exit-mode-grid').addEventListener('click', async (e) => {
    const card = e.target.closest('[data-exit-mode]');
    if (!card) return;
    const mode = card.dataset.exitMode;
    card.disabled = true;
    try {
      const r = await api('/api/exit-mode', {
        method: 'POST',
        body: JSON.stringify({ mode, profile: $('exit-vpn-select') ? $('exit-vpn-select').value : '' }),
      });
      toast(r.message || 'Exit mode updated');
      await loadOverview();
      setTimeout(() => loadIdentity(true), 1200);
    } catch (err) { toast(err.message, 'err'); }
    finally { card.disabled = false; }
  });
  $('btn-exit-newip').addEventListener('click', async () => {
    const em = (state.overview && state.overview.exit_mode) || 'direct';
    $('btn-exit-newip').disabled = true;
    try {
      if (em === 'tor' || em === 'vpn_tor') {
        await api('/api/tor/new-circuit', { method: 'POST' });
        toast('مدار جدید Tor ساخته شد (IP خروجی تغییر کرد)');
      } else if (em === 'vpn') {
        const r = await api('/api/opsec/anon/rotate', { method: 'POST' });
        toast(`سرور VPN تغییر کرد: ${r.profile}`);
      } else {
        toast('در حالت مستقیم IP سرور ثابت است — ابتدا VPN یا Tor را انتخاب کنید', 'err');
      }
      await loadOverview();
      setTimeout(() => loadIdentity(true), 1500);
    } catch (err) { toast(err.message, 'err'); }
    finally { $('btn-exit-newip').disabled = false; }
  });
  $('btn-hero-disconnect').addEventListener('click', async () => {
    try {
      await api('/api/profiles/disconnect', { method: 'POST' });
      toast('Disconnected');
      loadOverview();
    } catch (e) { toast(e.message, 'err'); }
  });

  $('toggle-tun').addEventListener('change', async (e) => {
    try {
      const r = await api('/api/toggles/tun', { method: 'POST', body: JSON.stringify({ on: e.target.checked }) });
      toast(r.message || 'TUN updated');
    } catch (err) {
      e.target.checked = !e.target.checked;
      toast(err.message, 'err');
    }
    loadOverview();
  });

  $('toggle-smart').addEventListener('change', async (e) => {
    try {
      const r = await api('/api/toggles/smart', { method: 'POST', body: JSON.stringify({ on: e.target.checked }) });
      toast(r.message || 'Smart mode updated');
    } catch (err) {
      e.target.checked = !e.target.checked;
      toast(err.message, 'err');
    }
    loadOverview();
  });

  $('btn-ip-mask').addEventListener('click', () => {
    state.revealIP = !state.revealIP;
    $('btn-ip-mask').textContent = state.revealIP ? t('hide') : t('reveal');
    loadIdentity(false);
  });
  $('btn-ip-refresh').addEventListener('click', () => loadIdentity(true));
  $('btn-doctor-run').addEventListener('click', loadDoctor);

  $('profile-tabs').addEventListener('click', (e) => {
    const b = e.target.closest('.seg');
    if (!b) return;
    state.cat = b.dataset.cat;
    $('profile-tabs').querySelectorAll('.seg').forEach((x) => x.classList.toggle('active', x === b));
    renderProfiles();
  });
  $('profile-search').addEventListener('input', (e) => {
    state.search = e.target.value;
    renderProfiles();
  });
  $('btn-sort-ping').addEventListener('click', () => {
    state.sortPing = !state.sortPing;
    $('btn-sort-ping').classList.toggle('btn-primary', state.sortPing);
    renderProfiles();
  });
  $('btn-ping-all').addEventListener('click', async () => {
    $('btn-ping-all').disabled = true;
    try {
      await api('/api/profiles/ping', { method: 'POST' });
      await loadProfiles();
      toast('TCP ping updated');
    } catch (e) { toast(e.message, 'err'); }
    finally { $('btn-ping-all').disabled = false; }
  });

  $('profiles-tbody').addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-act]');
    if (!btn) return;
    const act = btn.dataset.act, name = btn.dataset.name;
    btn.disabled = true;
    try {
      if (act === 'connect') {
        await api('/api/profiles/connect', { method: 'POST', body: JSON.stringify({ name }) });
        toast(`Connected to ${name}`);
      } else if (act === 'disconnect') {
        await api('/api/profiles/disconnect', { method: 'POST' });
        toast('Disconnected');
      } else if (act === 'test') {
        const r = await api('/api/profiles/test', { method: 'POST', body: JSON.stringify({ name }) });
        toast(r.message || 'HTTPS check complete');
      } else if (act === 'star') {
        await api('/api/profiles/star', { method: 'POST', body: JSON.stringify({ name }) });
      }
      await loadProfiles();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
    finally { btn.disabled = false; }
  });

  $('subs-list').addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-sub-upd]');
    if (!btn) return;
    btn.disabled = true;
    try {
      const r = await api('/api/subscriptions/update', { method: 'POST', body: JSON.stringify({ key: btn.dataset.subUpd }) });
      toast(r.message || 'Subscription updated');
      loadSubs();
    } catch (err) { toast(err.message, 'err'); }
    finally { btn.disabled = false; }
  });

  $('btn-route-assign').addEventListener('click', async () => {
    try {
      const r = await api('/api/routing/assign-all', { method: 'POST' });
      toast(r.message || 'Assigned');
      loadRouting();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('routing-tbody').addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-route-test]');
    if (!btn) return;
    btn.disabled = true;
    try {
      const r = await api('/api/routing/test', { method: 'POST', body: JSON.stringify({ profile: btn.dataset.routeTest }) });
      toast(r.message || 'Test complete');
    } catch (err) { toast(err.message, 'err'); }
    finally { btn.disabled = false; }
  });

  $('log-filters').addEventListener('click', (e) => {
    const b = e.target.closest('.seg');
    if (!b) return;
    state.logLvl = b.dataset.lvl;
    $('log-filters').querySelectorAll('.seg').forEach((x) => x.classList.toggle('active', x === b));
    renderLogs();
  });
  $('btn-logs-refresh').addEventListener('click', loadLogs);

  $('pass-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      const r = await api('/api/auth/password', {
        method: 'POST',
        body: JSON.stringify({ username: $('set-user').value, current: $('set-cur').value, next: $('set-new').value }),
      });
      state.user = r.username;
      state.csrf = r.csrf || state.csrf;
      $('set-cur').value = '';
      $('set-new').value = '';
      toast('Credentials updated');
    } catch (err) { toast(err.message, 'err'); }
  });

  // Import modal
  const openImport = () => { $('import-modal').classList.remove('hidden'); $('imp-name').focus(); };
  const closeImport = () => { $('import-modal').classList.add('hidden'); $('import-form').reset(); };
  $('btn-import-open').addEventListener('click', openImport);
  $('import-close').addEventListener('click', closeImport);
  $('import-cancel').addEventListener('click', closeImport);
  $('import-modal').addEventListener('click', (e) => { if (e.target === $('import-modal')) closeImport(); });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closeImport(); });
  $('import-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    $('import-submit').disabled = true;
    try {
      const r = await api('/api/profiles/import', {
        method: 'POST',
        body: JSON.stringify({ name: $('imp-name').value.trim(), source: $('imp-source').value.trim() }),
      });
      toast(r.message || 'Imported');
      closeImport();
      if (state.page === 'profiles') loadProfiles();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
    finally { $('import-submit').disabled = false; }
  });

  // OPSEC Panic, Revoke All, Access & Mesh Modals
  $('btn-panic').addEventListener('click', async () => {
    if (!confirm('Emergency Panic: immediately stop TUN, Smart monitor, and VPN service?')) return;
    try {
      await api('/api/opsec/panic', { method: 'POST' });
      toast('Emergency disconnect executed');
      loadOverview();
      if (state.page === 'opsec') loadOpsec();
    } catch (e) { toast(e.message, 'err'); }
  });

  $('btn-opsec-refresh').addEventListener('click', loadOpsec);
  $('btn-revoke-all').addEventListener('click', async () => {
    if (!confirm('Revoke all active web sessions immediately?')) return;
    try {
      await api('/api/auth/revoke-all', { method: 'POST' });
      toast('All sessions revoked');
      showAuth();
    } catch (e) { toast(e.message, 'err'); }
  });

  document.querySelectorAll('[data-close-modal]').forEach((b) => {
    b.addEventListener('click', () => $(b.dataset.closeModal).classList.add('hidden'));
  });
  $('btn-access-new').addEventListener('click', () => { $('access-modal').classList.remove('hidden'); $('acc-name').focus(); });
  $('btn-mesh-new').addEventListener('click', () => { $('mesh-modal').classList.remove('hidden'); $('mesh-name').focus(); });

  $('access-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/access/create', {
        method: 'POST',
        body: JSON.stringify({
          name: $('acc-name').value.trim(),
          protocol: $('acc-proto').value,
          subnet: $('acc-subnet').value.trim(),
          port: Number($('acc-port').value || 0),
        }),
      });
      toast('Access server plan created');
      $('access-modal').classList.add('hidden');
      $('access-form').reset();
      loadAccess();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('access-list').addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-acc-add-client]');
    if (!btn) return;
    const name = prompt('Enter client name (e.g. Laptop-01):');
    if (!name || !name.trim()) return;
    try {
      await api('/api/access/client/add', {
        method: 'POST',
        body: JSON.stringify({ server_id: Number(btn.dataset.accAddClient), name: name.trim() }),
      });
      toast('Client IP reserved');
      loadAccess();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('mesh-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/mesh/create', {
        method: 'POST',
        body: JSON.stringify({
          name: $('mesh-name').value.trim(),
          cidr: $('mesh-cidr').value.trim(),
          description: $('mesh-desc').value.trim(),
        }),
      });
      toast('Mesh network created');
      $('mesh-modal').classList.add('hidden');
      $('mesh-form').reset();
      loadMesh();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  });

  // --- INTERACTIVE LIVE FLOW SVG NETWORK TOPOLOGY GRAPH ---
  const topo = { data: null, filter: 'all', selectedUser: '', zoom: 1, selected: null, positions: {}, drag: null, liveTimer: null };

  function stopTopoLiveTimer() {
    if (topo.liveTimer) { clearInterval(topo.liveTimer); topo.liveTimer = null; }
  }
  function syncTopoLiveTimer() {
    stopTopoLiveTimer();
    const cb = $('topo-live-toggle');
    if (cb && cb.checked && state.page === 'topology') {
      topo.liveTimer = setInterval(() => {
        if (!topo.drag && state.page === 'topology') loadTopology();
      }, 2500);
    }
  }

  async function loadTopology() {
    try {
      topo.data = await api('/api/topology');
      renderTopology();
    } catch (e) { toast(e.message, 'err'); }
  }

  function renderTopology() {
    if (!topo.data) return;
    const svg = $('topo-svg');
    const allNodes = topo.data.nodes || [];
    const allEdges = topo.data.edges || [];
    const downBps = Number(topo.data.live_down_bps || 0);
    const upBps = Number(topo.data.live_up_bps || 0);
    const totalBps = downBps + upBps;

    const ratePill = $('topo-rate-pill');
    if (ratePill) {
      const src = topo.data.primary_iface ? `[${topo.data.primary_iface}] ` : '';
      ratePill.textContent = `${src}↓ ${fmtBytes(downBps)}/s · ↑ ${fmtBytes(upBps)}/s`;
    }

    // Update live User KPI summary strip & User Filter dropdown
    const usersList = topo.data.users || [];
    const onCnt = Number(topo.data.online_users || 0);
    const totCnt = Number(topo.data.total_users || usersList.length);
    const trfCnt = Number(topo.data.active_traffic_users || 0);
    if ($('topo-kpi-online')) $('topo-kpi-online').textContent = `🟢 آنلاین: ${onCnt} / ${totCnt}`;
    if ($('topo-kpi-traffic')) $('topo-kpi-traffic').textContent = `⚡ ترافیک فعال: ${trfCnt}`;
    if ($('topo-kpi-users-rate')) $('topo-kpi-users-rate').textContent = `Users: ↓ ${fmtBytes(topo.data.users_down_bps || 0)}/s · ↑ ${fmtBytes(topo.data.users_up_bps || 0)}/s`;
    if ($('topo-clear-user')) $('topo-clear-user').classList.toggle('hidden', !topo.selectedUser);

    const userSel = $('topo-user-filter');
    if (userSel) {
      const prev = topo.selectedUser;
      const opts = [`<option value="">همه کاربران (${onCnt} آنلاین / ${totCnt} کل)</option>`];
      usersList.forEach((u) => {
        const icon = u.has_traffic ? '⚡' : u.online ? '🟢' : '⚪';
        const rate = u.has_traffic ? ` · ${fmtBytes((u.down_bps || 0) + (u.up_bps || 0))}/s` : '';
        opts.push(`<option value="${esc(u.id)}" ${u.id === prev ? 'selected' : ''}>${icon} ${esc(u.name)} (${esc(u.ip)}${rate})</option>`);
      });
      userSel.innerHTML = opts.join('');
    }

    // Compute filtered nodes
    const matchedClientServers = new Set();
    const nodes = allNodes.filter((n) => {
      if (topo.selectedUser) {
        if (n.id === topo.selectedUser) {
          if (n.server_id) matchedClientServers.add(n.server_id);
          return true;
        }
        const targetUserNode = allNodes.find((x) => x.id === topo.selectedUser);
        if (targetUserNode && targetUserNode.server_id && n.id === targetUserNode.server_id) return true;
        return n.kind === 'core' || n.kind === 'vpn' || n.kind === 'internet';
      }
      if (topo.filter === 'all') return true;
      if (topo.filter === 'online') {
        if (n.kind === 'client') {
          if (n.online && n.server_id) matchedClientServers.add(n.server_id);
          return !!n.online;
        }
        if (n.kind === 'access') return !!n.online;
        return n.kind === 'core' || n.kind === 'vpn' || n.kind === 'internet';
      }
      if (topo.filter === 'traffic') {
        if (n.kind === 'client') return !!n.has_traffic;
        if (n.kind === 'access') return !!n.has_traffic || !!n.online;
        return n.kind === 'core' || n.kind === 'vpn' || n.kind === 'internet';
      }
      if (topo.filter === 'client') {
        return n.kind === 'client' || n.kind === 'access' || n.kind === 'core' || n.kind === 'vpn' || n.kind === 'internet';
      }
      if (n.kind === 'core' || n.kind === 'host' || n.kind === 'internet') return true;
      return n.kind === topo.filter;
    });
    const nodeIds = new Set(nodes.map((n) => n.id));
    const edges = allEdges.filter((e) => nodeIds.has(e.from) && nodeIds.has(e.to));

    const maxLayer = Math.max(3, ...nodes.map((n) => n.layer || 0));
    const colCount = maxLayer + 1;
    const cols = Array.from({ length: colCount }, () => []);
    nodes.forEach((n) => cols[Math.max(0, Math.min(maxLayer, n.layer || 0))].push(n));

    const nodeW = 204, nodeH = 62, rowStep = 84;
    const maxRows = Math.max(1, ...cols.map((c) => c.length));
    const W = Math.max(1080, colCount * 255);
    const H = Math.max(680, maxRows * rowStep + 76);
    svg.setAttribute('viewBox', `0 0 ${W} ${H}`);
    svg.style.height = H + 'px';
    const colGap = (W - 64 - nodeW) / Math.max(1, colCount - 1);
    const colX = Array.from({ length: colCount }, (_, ci) => Math.round(32 + ci * colGap));
    const pos = {};

    cols.forEach((list, ci) => {
      const totalH = (list.length - 1) * rowStep + nodeH;
      const startY = Math.max(32, Math.round((H - totalH) / 2));
      list.forEach((n, idx) => {
        pos[n.id] = topo.positions[n.id]
          ? { x: topo.positions[n.id].x, y: topo.positions[n.id].y }
          : { x: colX[ci], y: startY + idx * rowStep };
      });
    });

    const edgeSVG = edges.map((e) => {
      const a = pos[e.from], b = pos[e.to];
      if (!a || !b) return '';
      const x1 = a.x + nodeW, y1 = a.y + nodeH / 2;
      const x2 = b.x, y2 = b.y + nodeH / 2;
      const mx = (x1 + x2) / 2;
      const d = `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`;
      const lx = mx, ly = (y1 + y2) / 2 - 5;
      const eBps = Number(e.bps || 0);
      const intensity = eBps > 0 ? Math.min(1, Math.log10(1 + eBps / 1024) / 4) : 0;
      const strokeW = (2.0 + intensity * 3.5).toFixed(2);
      const dur = (2.4 - intensity * 1.95).toFixed(2);
      const flowing = e.active && eBps > 0;
      const style = flowing ? `style="stroke-width:${strokeW};animation-duration:${dur}s"` : '';
      const lbl = eBps > 0 ? `${e.label ? e.label + ' · ' : ''}${fmtBytes(eBps)}/s` : (e.label || '');
      return `<g>
        <path d="${d}" class="topo-edge kind-${esc(e.kind)} ${flowing ? 'active' : ''}" ${style} />
        ${lbl ? `<text x="${lx}" y="${ly}" text-anchor="middle" class="topo-edge-lbl">${esc(lbl)}</text>` : ''}
      </g>`;
    }).join('');

    const nodeSVG = nodes.map((n) => {
      const p = pos[n.id];
      const dotColor = n.has_traffic ? '#10b981' : n.status === 'ok' ? 'var(--success)' : n.status === 'warn' ? 'var(--warning)' : 'var(--muted)';
      const sel = topo.selected === n.id ? 'selected' : '';
      const trfCls = n.has_traffic ? 'has-traffic' : '';
      return `<g class="topo-node st-${esc(n.status)} kind-${esc(n.kind)} ${trfCls} ${sel}" data-topo-id="${esc(n.id)}" transform="translate(${p.x},${p.y})">
        <rect width="${nodeW}" height="${nodeH}" />
        <circle cx="16" cy="21" r="4.5" fill="${dotColor}" />
        <text x="28" y="25" class="topo-node-title">${esc(n.label.slice(0, 23))}</text>
        <text x="14" y="45" class="topo-node-sub">${esc((n.sub || '').slice(0, 29))}</text>
      </g>`;
    }).join('');

    svg.innerHTML = `<g>${edgeSVG}${nodeSVG}</g>`;
    svg.style.transform = `scale(${topo.zoom})`;
    $('topo-zoom-reset').textContent = Math.round(topo.zoom * 100) + '%';

    if (topo.selected) {
      const found = nodes.find((n) => n.id === topo.selected);
      if (found) showTopoInspector(found);
    } else if (nodes.length) {
      const core = nodes.find((n) => n.id === 'core') || nodes[0];
      showTopoInspector(core);
    }
  }

  function showTopoInspector(n) {
    topo.selected = n.id;
    $('topo-ins-title').textContent = n.label;
    $('topo-ins-sub').textContent = n.sub || n.kind;
    const cls = n.status === 'ok' ? 'pill-ok' : n.status === 'warn' ? 'pill-warn' : 'pill-muted';
    $('topo-ins-badge').className = `pill ${cls}`;
    $('topo-ins-badge').textContent = n.status.toUpperCase();
    const meta = n.meta || {};
    const entries = Object.entries(meta).filter(([, v]) => v !== '');
    $('topo-ins-body').innerHTML = entries.length
      ? entries.map(([k, v]) => `<div class="kv-row"><span class="muted">${esc(k)}</span><span class="mono" dir="ltr">${esc(v)}</span></div>`).join('')
      : `<div class="muted small">No additional metadata.</div>`;

    // Quick Actions per node type
    const acts = [];
    if (n.kind === 'site' && meta.URL) {
      acts.push(`<a href="${esc(meta.URL)}" target="_blank" rel="noopener" class="btn btn-primary btn-xs">Open Site</a>`);
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="sites">Manage Sites</button>`);
    } else if (n.kind === 'vpn') {
      acts.push(`<button type="button" class="btn btn-danger btn-xs" data-topo-disconnect="1">Disconnect VPN</button>`);
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="profiles">Profiles</button>`);
    } else if (n.kind === 'route') {
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="routing">Open Routing</button>`);
    } else if (n.kind === 'client') {
      acts.push(`<button type="button" class="btn btn-primary btn-xs" data-topo-focus-user="${esc(n.id)}">فیلتر مسیر این کاربر</button>`);
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="access">Manage Access</button>`);
    } else if (n.kind === 'access') {
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="access">Manage Access</button>`);
    } else if (n.kind === 'mesh') {
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="mesh">Manage Mesh</button>`);
    } else if (n.kind === 'core') {
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="insights">App Insights</button>`);
      acts.push(`<button type="button" class="btn btn-secondary btn-xs" data-topo-jump="opsec">OPSEC</button>`);
    }
    if ($('topo-ins-actions')) $('topo-ins-actions').innerHTML = acts.join('');
  }

  function svgPoint(svg, evt) {
    const pt = svg.createSVGPoint();
    pt.x = evt.clientX;
    pt.y = evt.clientY;
    const ctm = svg.getScreenCTM();
    return ctm ? pt.matrixTransform(ctm.inverse()) : { x: 0, y: 0 };
  }

  $('topo-svg').addEventListener('pointerdown', (e) => {
    const g = e.target.closest('[data-topo-id]');
    if (!g || !topo.data) return;
    const id = g.dataset.topoId;
    const n = (topo.data.nodes || []).find((x) => x.id === id);
    if (!n) return;
    showTopoInspector(n);
    const m = g.getAttribute('transform') || '';
    const match = m.match(/translate\(([^,]+),([^)]+)\)/);
    const curX = match ? parseFloat(match[1]) : 0;
    const curY = match ? parseFloat(match[2]) : 0;
    const p = svgPoint($('topo-svg'), e);
    topo.drag = { id, offX: p.x - curX, offY: p.y - curY, moved: false };
    g.classList.add('dragging');
    try { $('topo-svg').setPointerCapture(e.pointerId); } catch (_) {}
  });

  $('topo-svg').addEventListener('pointermove', (e) => {
    if (!topo.drag) return;
    const p = svgPoint($('topo-svg'), e);
    const vb = $('topo-svg').viewBox.baseVal;
    const maxX = Math.max(764, (vb ? vb.width : 1200) - 210);
    const maxY = Math.max(500, (vb ? vb.height : 680) - 68);
    const nx = Math.max(8, Math.min(maxX, Math.round(p.x - topo.drag.offX)));
    const ny = Math.max(8, Math.min(maxY, Math.round(p.y - topo.drag.offY)));
    topo.positions[topo.drag.id] = { x: nx, y: ny };
    topo.drag.moved = true;
    renderTopology();
  });

  const endTopoDrag = () => {
    if (!topo.drag) return;
    topo.drag = null;
    renderTopology();
  };
  $('topo-svg').addEventListener('pointerup', endTopoDrag);
  $('topo-svg').addEventListener('pointercancel', endTopoDrag);

  if ($('topo-ins-actions')) {
    $('topo-ins-actions').addEventListener('click', async (e) => {
      const jmp = e.target.closest('[data-topo-jump]');
      if (jmp) { switchPage(jmp.dataset.topoJump); return; }
      const foc = e.target.closest('[data-topo-focus-user]');
      if (foc) {
        topo.selectedUser = foc.dataset.topoFocusUser;
        topo.positions = {};
        renderTopology();
        return;
      }
      const disc = e.target.closest('[data-topo-disconnect]');
      if (disc) {
        try {
          await api('/api/profiles/disconnect', { method: 'POST' });
          toast('Disconnected');
          loadTopology();
          loadOverview();
        } catch (err) { toast(err.message, 'err'); }
      }
    });
  }
  if ($('topo-user-filter')) {
    $('topo-user-filter').addEventListener('change', (e) => {
      topo.selectedUser = e.target.value;
      topo.positions = {};
      if (topo.selectedUser && topo.data) {
        const uNode = (topo.data.nodes || []).find((x) => x.id === topo.selectedUser);
        if (uNode) topo.selected = uNode.id;
      }
      renderTopology();
    });
  }
  if ($('topo-clear-user')) {
    $('topo-clear-user').addEventListener('click', () => {
      topo.selectedUser = '';
      topo.positions = {};
      renderTopology();
    });
  }
  $('topo-filters').addEventListener('click', (e) => {
    const b = e.target.closest('.seg');
    if (!b) return;
    topo.filter = b.dataset.tfilter;
    $('topo-filters').querySelectorAll('.seg').forEach((x) => x.classList.toggle('active', x === b));
    renderTopology();
  });
  $('topo-zoom-in').addEventListener('click', () => { topo.zoom = Math.min(1.6, +(topo.zoom + 0.15).toFixed(2)); renderTopology(); });
  $('topo-zoom-out').addEventListener('click', () => { topo.zoom = Math.max(0.6, +(topo.zoom - 0.15).toFixed(2)); renderTopology(); });
  $('topo-zoom-reset').addEventListener('click', () => { topo.zoom = 1; renderTopology(); });
  $('topo-layout-reset').addEventListener('click', () => { topo.positions = {}; topo.zoom = 1; renderTopology(); toast('Layout reset'); });
  $('topo-live-toggle').addEventListener('change', syncTopoLiveTimer);
  $('topo-refresh').addEventListener('click', loadTopology);

  // --- ROUTING ADVANCED HANDLERS ---
  $('btn-route-add').addEventListener('click', async () => {
    try {
      const d = await api('/api/routing/candidates');
      const cands = d.candidates || [];
      if (!cands.length) { toast('All eligible profiles already have VIPs', 'err'); return; }
      $('rt-add-profile').innerHTML = cands.map((c) => `<option value="${esc(c.name)}">${esc(c.name)} (${esc(c.kind)})</option>`).join('');
      $('rt-add-ip').value = d.suggested_vip || '';
      $('route-add-modal').classList.remove('hidden');
    } catch (e) { toast(e.message, 'err'); }
  });

  $('route-add-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/routing/add', {
        method: 'POST',
        body: JSON.stringify({ profile: $('rt-add-profile').value, ip: $('rt-add-ip').value.trim() }),
      });
      toast('Virtual IP route added');
      $('route-add-modal').classList.add('hidden');
      loadRouting();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('route-edit-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/routing/edit', {
        method: 'POST',
        body: JSON.stringify({
          profile: $('rt-edit-profile').value,
          field: $('rt-edit-field').value,
          value: $('rt-edit-val').value.trim(),
        }),
      });
      toast('Route updated');
      $('route-edit-modal').classList.add('hidden');
      loadRouting();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('routing-tbody').addEventListener('click', async (e) => {
    const editBtn = e.target.closest('[data-route-edit]');
    if (editBtn) {
      $('rt-edit-profile').value = editBtn.dataset.routeEdit;
      $('rt-edit-title').textContent = 'Edit Route · ' + editBtn.dataset.routeEdit;
      $('rt-edit-val').value = editBtn.dataset.routeIp || '';
      $('route-edit-modal').classList.remove('hidden');
      return;
    }
    const rmBtn = e.target.closest('[data-route-rm]');
    if (rmBtn) {
      const p = rmBtn.dataset.routeRm;
      if (!confirm(`Remove VIP route for ${p}?`)) return;
      try {
        await api('/api/routing/remove', { method: 'POST', body: JSON.stringify({ profile: p }) });
        toast('Route removed');
        loadRouting();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  // --- ACCESS SERVER ADVANCED HANDLERS ---
  $('access-list').addEventListener('click', async (e) => {
    const tglSrv = e.target.closest('[data-acc-toggle]');
    if (tglSrv) {
      tglSrv.disabled = true;
      try {
        const r = await api('/api/access/toggle', {
          method: 'POST',
          body: JSON.stringify({ server_id: Number(tglSrv.dataset.accToggle), start: tglSrv.dataset.start === 'true' }),
        });
        toast(r.message || 'Updated');
        loadAccess();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
      finally { tglSrv.disabled = false; }
      return;
    }
    const delSrv = e.target.closest('[data-acc-del]');
    if (delSrv) {
      if (!confirm('Delete this Access Server plan?')) return;
      try {
        await api('/api/access/delete', { method: 'POST', body: JSON.stringify({ server_id: Number(delSrv.dataset.accDel) }) });
        toast('Server deleted');
        loadAccess();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const cfgBtn = e.target.closest('[data-cli-cfg]');
    if (cfgBtn) {
      const [sid, cid] = cfgBtn.dataset.cliCfg.split(':').map(Number);
      const srv = accessCache.find((x) => x.id === sid);
      const cli = srv && srv.clients.find((x) => x.id === cid);
      if (!cli) return;
      $('cli-cfg-sid').value = sid;
      $('cli-cfg-cid').value = cid;
      $('cli-cfg-title').textContent = `Configure · ${cli.name} (${cli.ip})`;
      $('cli-cfg-exit').innerHTML = exitOptionsCache.map((o) => `<option value="${esc(o.key)}" ${o.key === (cli.exit_raw || '') ? 'selected' : ''}>${esc(o.label)}</option>`).join('');
      $('cli-cfg-limits').value = cli.limits || '';
      $('cli-cfg-policy').value = cli.policy || '';
      $('cli-cfg-disabled').checked = !!cli.disabled;
      $('client-cfg-modal').classList.remove('hidden');
    }
  });

  $('client-cfg-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/access/client/config', {
        method: 'POST',
        body: JSON.stringify({
          server_id: Number($('cli-cfg-sid').value),
          client_id: Number($('cli-cfg-cid').value),
          exit: $('cli-cfg-exit').value,
          limits: $('cli-cfg-limits').value.trim(),
          policy: $('cli-cfg-policy').value.trim(),
          disabled: $('cli-cfg-disabled').checked,
        }),
      });
      toast('Client policy saved');
      $('client-cfg-modal').classList.add('hidden');
      loadAccess();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('cli-cfg-delete').addEventListener('click', async () => {
    if (!confirm('Remove this client reservation?')) return;
    try {
      await api('/api/access/client/delete', {
        method: 'POST',
        body: JSON.stringify({
          server_id: Number($('cli-cfg-sid').value),
          client_id: Number($('cli-cfg-cid').value),
        }),
      });
      toast('Client removed');
      $('client-cfg-modal').classList.add('hidden');
      loadAccess();
    } catch (err) { toast(err.message, 'err'); }
  });

  // --- INTERNAL WEBSITES & cPANEL CONTROL CENTER ---
  let sitesDefaultIP = '127.0.0.1';
  let serverIPsCache = [];
  let sitesCache = [];
  let activeSiteID = '';
  let activeSiteDir = '';
  let activeFilePath = '';
  let cpRoutes = [];

  function populateIPSelect(el, selectedIP) {
    const ips = serverIPsCache.length ? serverIPsCache : [{ ip: sitesDefaultIP, label: sitesDefaultIP }];
    const opts = ips.map((x) => `<option value="${esc(x.ip)}" ${x.ip === selectedIP ? 'selected' : ''}>${esc(x.label)}</option>`);
    if (selectedIP && !ips.some((x) => x.ip === selectedIP)) {
      opts.unshift(`<option value="${esc(selectedIP)}" selected>${esc(selectedIP)} (custom)</option>`);
    }
    el.innerHTML = opts.join('');
  }

  async function loadSites() {
    try {
      const d = await api('/api/sites');
      sitesDefaultIP = d.default_ip || '127.0.0.1';
      serverIPsCache = d.server_ips || [];
      sitesCache = d.sites || [];
      if (!sitesCache.length) {
        $('sites-list').innerHTML = `<div class="empty-state">${t('empty_sites')}</div>`;
      } else {
        $('sites-list').innerHTML = sitesCache.map((s) => {
          const isProxy = s.mode === 'proxy';
          const rCount = (s.routes || []).length;
          const badges = [
            `<span class="pill ${isProxy ? 'pill-info' : 'pill-muted'}">${isProxy ? 'PROXY' : 'STATIC'}</span>`,
            s.use_tls ? `<span class="pill pill-ok">HTTPS</span>` : '',
            s.protected ? `<span class="pill pill-warn">LOCKED</span>` : '',
            s.allowed_ips ? `<span class="pill pill-info">ACL</span>` : '',
            rCount ? `<span class="pill pill-muted">${rCount} routes</span>` : '',
          ].filter(Boolean).join(' ');
          return `
          <div class="panel">
            <div class="panel-head">
              <div>
                <h3 class="panel-title">${esc(s.name)} ${badges}</h3>
                <p class="panel-sub mono" dir="ltr"><a href="${esc(s.url)}" target="_blank" rel="noopener" style="color:var(--accent);text-decoration:none">${esc(s.url)}</a>${s.vip ? ` · VIP ${esc(s.vip)}` : ''}</p>
              </div>
              <span class="pill ${s.running ? 'pill-ok' : 'pill-muted'}"><span class="dot"></span>${s.running ? 'RUNNING' : 'STOPPED'}</span>
            </div>
            <div class="mono small muted" dir="ltr" style="overflow:hidden;text-overflow:ellipsis">${isProxy ? `→ ${esc(s.proxy_target)}` : esc(s.root_dir)}</div>
            <div class="kpi-strip">
              <div class="kpi-box"><div class="kpi-val c-info mono">${s.total_reqs}</div><div class="kpi-lbl">Requests</div></div>
              <div class="kpi-box"><div class="kpi-val mono">${fmtBytes(s.total_bytes || 0)}</div><div class="kpi-lbl">Traffic</div></div>
              <div class="kpi-box"><div class="kpi-val c-ok mono">${isProxy ? 'RP' : s.file_count}</div><div class="kpi-lbl">${isProxy ? 'Mode' : 'Files'}</div></div>
            </div>
            <div class="panel-foot">
              <div class="row-actions">
                <button class="btn ${s.running ? 'btn-secondary' : 'btn-primary'} btn-xs" data-site-toggle="${esc(s.id)}" data-start="${!s.running}">${s.running ? 'Stop' : 'Start'}</button>
                <button class="btn btn-primary btn-xs" data-site-cpanel="${esc(s.id)}">cPanel Manage</button>
                ${!isProxy ? `<button class="btn btn-secondary btn-xs" data-site-zip="${esc(s.id)}">Deploy .zip</button>` : ''}
              </div>
              <button class="btn btn-danger btn-xs" data-site-del="${esc(s.id)}">Delete</button>
            </div>
          </div>`;
        }).join('');
      }
      const vips = d.vip_services || [];
      $('vip-services-wrap').classList.toggle('hidden', vips.length === 0);
      $('vip-services-tbody').innerHTML = vips.map((v) => `
        <tr>
          <td><strong>${esc(v.name)}</strong></td>
          <td class="small muted">${esc(v.server_name)}</td>
          <td class="mono c-info" dir="ltr">http://${esc(v.vip)}</td>
          <td class="mono small" dir="ltr">${esc(v.target)}</td>
          <td class="mono small muted">${v.users}u · ${v.groups}g</td>
          <td>
            <button class="btn ${v.enabled ? 'btn-secondary' : 'btn-primary'} btn-xs" data-vip-toggle="${v.server_id}:${v.id}:${!v.enabled}">${v.enabled ? 'Enabled' : 'Disabled'}</button>
          </td>
        </tr>
      `).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  $('btn-site-new').addEventListener('click', async () => {
    populateIPSelect($('site-ip'), sitesDefaultIP);
    try {
      const d = await api('/api/access');
      const opts = ['<option value="0">LAN / Direct only (no VPN VIP)</option>'];
      (d.servers || []).forEach((s) => opts.push(`<option value="${s.id}">${esc(s.name)} (${esc(s.protocol)} · ${esc(s.subnet)})</option>`));
      $('site-access-srv').innerHTML = opts.join('');
    } catch (_) {}
    $('site-create-modal').classList.remove('hidden');
    $('site-name').focus();
  });

  $('site-mode').addEventListener('change', () => {
    $('site-proxy-wrap').classList.toggle('hidden', $('site-mode').value !== 'proxy');
  });

  $('site-create-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      const r = await api('/api/sites/create', {
        method: 'POST',
        body: JSON.stringify({
          name: $('site-name').value.trim(),
          mode: $('site-mode').value,
          proxy_target: $('site-proxy-target').value.trim(),
          use_tls: $('site-tls').checked,
          basic_user: $('site-auth-user').value.trim(),
          basic_pass: $('site-auth-pass').value,
          bind_ip: $('site-ip').value.trim(),
          port: Number($('site-port').value || 0),
          root_dir: $('site-root-dir').value.trim(),
          access_server_id: Number($('site-access-srv').value || 0),
        }),
      });
      const sch = r.site.use_tls ? 'https' : 'http';
      toast(`Website live on ${sch}://${r.site.bind_ip}:${r.site.port}`);
      $('site-create-modal').classList.add('hidden');
      $('site-create-form').reset();
      $('site-proxy-wrap').classList.add('hidden');
      loadSites();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  });

  let cpLogsCache = [];
  let cpEnvPairs = [];

  function switchCPTab(tab) {
    $('cp-tabs').querySelectorAll('.seg').forEach((b) => b.classList.toggle('active', b.dataset.cptab === tab));
    ['overview', 'files', 'network', 'routes', 'backups', 'cron', 'env', 'logs'].forEach((k) => {
      $(`cp-pane-${k}`).classList.toggle('hidden', k !== tab);
    });
    if (tab === 'overview') refreshSiteAnalytics();
    if (tab === 'files') refreshSiteFiles();
    if (tab === 'backups') refreshSiteBackups();
    if (tab === 'cron') renderSiteCrons();
    if (tab === 'env') refreshSiteEnv();
    if (tab === 'logs') refreshSiteLogs();
  }
  $('cp-tabs').addEventListener('click', (e) => {
    const b = e.target.closest('[data-cptab]');
    if (b) switchCPTab(b.dataset.cptab);
  });

  function parseHeadersText(txt) {
    const out = {};
    String(txt || '').split('\n').forEach((ln) => {
      const idx = ln.indexOf(':');
      if (idx > 0) {
        const k = ln.slice(0, idx).trim();
        const v = ln.slice(idx + 1).trim();
        if (k && v) out[k] = v;
      }
    });
    return out;
  }

  async function openSiteCPanel(id) {
    const site = sitesCache.find((x) => x.id === id);
    if (!site) return;
    activeSiteID = id;
    activeSiteDir = '';
    activeFilePath = '';
    $('sf-title').textContent = `cPanel · ${site.name}`;
    $('sf-root').textContent = `${site.url}  ·  ${site.root_dir}`;
    $('cp-open-url').href = site.url;
    $('sf-editor').value = '';
    $('sf-editing-path').textContent = 'Select a file to edit…';
    if ($('sf-search')) $('sf-search').value = '';

    // Populate IP & Security tab
    populateIPSelect($('cp-bind-ip'), site.bind_ip);
    $('cp-port').value = site.port;
    $('cp-root-dir').value = site.root_dir || '';
    $('cp-index-file').value = site.index_file || 'index.html';
    $('cp-error-404').value = site.error_404 || '';
    $('cp-mode').value = site.mode || 'static';
    $('cp-proxy-target').value = site.proxy_target || '';
    $('cp-allowed-ips').value = site.allowed_ips || '';
    $('cp-ratelimit').value = site.rate_limit_rpm || 0;
    $('cp-tls').checked = !!site.use_tls;
    $('cp-gzip').checked = !!site.enable_gzip;
    $('cp-autoindex').checked = !!site.auto_index;
    $('cp-maint').checked = !!site.maintenance;
    $('cp-headers').value = Object.entries(site.custom_headers || {}).map(([k, v]) => `${k}: ${v}`).join('\n');
    $('cp-auth-user').value = site.basic_user || '';
    $('cp-auth-pass').value = '';
    $('cp-clear-auth').checked = false;

    // Populate Path Routes tab
    cpRoutes = (site.routes || []).map((r) => ({ ...r }));
    renderCPRoutes();

    $('site-files-modal').classList.remove('hidden');
    switchCPTab('overview');
  }

  async function refreshSiteAnalytics() {
    if (!activeSiteID) return;
    try {
      const d = await api(`/api/sites/analytics?id=${encodeURIComponent(activeSiteID)}`);
      $('sf-disk-pill').textContent = fmtBytes(d.disk_bytes || 0);
      $('cp-ov-kpis').innerHTML = `
        <div class="kpi-box"><div class="kpi-val ${d.running ? 'c-ok' : 'muted'} mono">${d.maintenance ? 'MAINT' : (d.running ? 'ONLINE' : 'STOPPED')}</div><div class="kpi-lbl">State (${esc(d.uptime)})</div></div>
        <div class="kpi-box"><div class="kpi-val c-info mono">${d.total_reqs}</div><div class="kpi-lbl">Requests</div></div>
        <div class="kpi-box"><div class="kpi-val mono">${fmtBytes(d.total_bytes || 0)}</div><div class="kpi-lbl">Bandwidth</div></div>
        <div class="kpi-box"><div class="kpi-val c-sec mono">${fmtBytes(d.bps || 0)}/s</div><div class="kpi-lbl">Live Rate</div></div>
        <div class="kpi-box"><div class="kpi-val mono">${fmtBytes(d.disk_bytes || 0)}</div><div class="kpi-lbl">Disk Usage</div></div>
        <div class="kpi-box"><div class="kpi-val c-ok mono">${d.file_count}</div><div class="kpi-lbl">Files</div></div>
      `;
      const sc = d.status_codes || {};
      $('cp-ov-status').innerHTML = `
        <div class="kpi-box"><div class="kpi-val c-ok mono">${sc['2xx'] || 0}</div><div class="kpi-lbl">2xx OK</div></div>
        <div class="kpi-box"><div class="kpi-val c-info mono">${sc['3xx'] || 0}</div><div class="kpi-lbl">3xx Redir</div></div>
        <div class="kpi-box"><div class="kpi-val c-warn mono">${sc['4xx'] || 0}</div><div class="kpi-lbl">4xx Client</div></div>
        <div class="kpi-box"><div class="kpi-val c-err mono">${sc['5xx'] || 0}</div><div class="kpi-lbl">5xx Server</div></div>
      `;
      const paths = d.top_paths || [];
      $('cp-ov-paths').innerHTML = paths.length
        ? paths.map((p) => `<div class="kv-row"><span class="mono small" dir="ltr">${esc(p.key)}</span><span class="pill pill-info mono">${p.count}</span></div>`).join('')
        : `<div class="muted small">No traffic yet.</div>`;
      const ips = d.top_ips || [];
      $('cp-ov-ips').innerHTML = ips.length
        ? ips.map((p) => `<div class="kv-row"><span class="mono small" dir="ltr">${esc(p.key)}</span><span class="pill pill-muted mono">${p.count}</span></div>`).join('')
        : `<div class="muted small">No client IPs yet.</div>`;
    } catch (e) { toast(e.message, 'err'); }
  }

  function renderCrumbs() {
    const parts = activeSiteDir ? activeSiteDir.split('/').filter(Boolean) : [];
    const html = [`<button type="button" class="cp-crumb" data-crumb="">/</button>`];
    let acc = '';
    parts.forEach((p) => {
      acc = acc ? `${acc}/${p}` : p;
      html.push(`<span class="muted">/</span><button type="button" class="cp-crumb" data-crumb="${esc(acc)}">${esc(p)}</button>`);
    });
    $('sf-breadcrumbs').innerHTML = html.join('');
    $('sf-up-btn').disabled = parts.length === 0;
  }

  function renderFileRows(entries) {
    $('sf-list').innerHTML = entries.length ? entries.map((f) => {
      const isZip = !f.is_dir && f.name.toLowerCase().endsWith('.zip');
      return `<tr>
        <td class="mono small" dir="ltr">
          <button type="button" class="btn-ghost btn-xs mono" style="border:none;padding:2px 4px" data-sf-item="${esc(f.path)}" data-sf-dir="${f.is_dir ? '1' : '0'}">
            ${f.is_dir ? '📁' : (isZip ? '📦' : '📄')} ${esc(f.name)}
          </button>
        </td>
        <td class="mono small muted" dir="ltr">${f.is_dir ? '—' : fmtBytes(f.size)}</td>
        <td><button type="button" class="btn-ghost btn-xs mono" style="border:none" data-sf-chmod="${esc(f.path)}" data-sf-perm="${esc(f.perm)}">${esc(f.perm)}</button></td>
        <td class="col-actions">
          <div class="row-actions">
            ${isZip ? `<button type="button" class="btn btn-primary btn-xs" data-sf-unzip="${esc(f.path)}" title="Extract .zip">Unzip</button>` : ''}
            ${!f.is_dir ? `<a class="btn btn-secondary btn-xs" href="/api/sites/file/download?id=${encodeURIComponent(activeSiteID)}&path=${encodeURIComponent(f.path)}" title="Download">↓</a>` : ''}
            <button type="button" class="btn btn-secondary btn-xs" data-sf-copy="${esc(f.path)}" title="Copy">⧉</button>
            <button type="button" class="btn btn-secondary btn-xs" data-sf-ren="${esc(f.path)}" title="Rename">✎</button>
            <button type="button" class="btn btn-danger btn-xs" data-sf-del="${esc(f.path)}" title="Delete">×</button>
          </div>
        </td>
      </tr>`;
    }).join('') : `<tr><td colspan="4" class="muted small" style="text-align:center;padding:20px">Empty folder</td></tr>`;
  }

  async function refreshSiteFiles() {
    if (!activeSiteID) return;
    const q = $('sf-search') ? $('sf-search').value.trim() : '';
    try {
      if (q) {
        const d = await api(`/api/sites/file/search?id=${encodeURIComponent(activeSiteID)}&q=${encodeURIComponent(q)}`);
        renderFileRows(d.entries || []);
        return;
      }
      const d = await api(`/api/sites/files?id=${encodeURIComponent(activeSiteID)}&dir=${encodeURIComponent(activeSiteDir)}`);
      activeSiteDir = d.dir || '';
      $('sf-disk-pill').textContent = fmtBytes(d.disk_bytes || 0);
      renderCrumbs();
      const entries = d.entries || [];
      renderFileRows(entries);
      if (!activeFilePath && !activeSiteDir && entries.some((f) => !f.is_dir && f.path === 'index.html')) {
        loadSiteFile('index.html');
      }
    } catch (e) { toast(e.message, 'err'); }
  }

  async function loadSiteFile(path) {
    activeFilePath = path;
    $('sf-editing-path').textContent = path;
    try {
      const d = await api(`/api/sites/file?id=${encodeURIComponent(activeSiteID)}&path=${encodeURIComponent(path)}`);
      $('sf-editor').value = d.content || '';
    } catch (e) {
      $('sf-editor').value = '';
    }
  }

  function renderCPRoutes() {
    $('cpr-list').innerHTML = cpRoutes.length ? cpRoutes.map((r, i) => `
      <div class="check-row">
        <div class="mono small" dir="ltr">
          <span class="tag">${esc(r.action.toUpperCase())}</span>
          <strong>${esc(r.prefix)}</strong>
          <span class="muted">→ ${esc(r.target)}</span>
        </div>
        <button type="button" class="btn btn-danger btn-xs" data-cpr-del="${i}">×</button>
      </div>
    `).join('') : `<div class="muted small">No custom URL path routes configured.</div>`;
  }

  async function refreshSiteBackups() {
    if (!activeSiteID) return;
    try {
      const d = await api(`/api/sites/backups?id=${encodeURIComponent(activeSiteID)}`);
      const list = d.backups || [];
      $('cp-bkp-tbody').innerHTML = list.length ? list.map((b) => `
        <tr>
          <td class="mono small" dir="ltr">📦 ${esc(b.file)}</td>
          <td class="mono small muted" dir="ltr">${fmtBytes(b.size)}</td>
          <td class="mono small muted" dir="ltr">${esc(b.mod)}</td>
          <td class="col-actions">
            <div class="row-actions">
              <a class="btn btn-secondary btn-xs" href="/api/sites/backups/download?id=${encodeURIComponent(activeSiteID)}&file=${encodeURIComponent(b.file)}">Download</a>
              <button type="button" class="btn btn-primary btn-xs" data-bkp-restore="${esc(b.file)}">Restore</button>
              <button type="button" class="btn btn-danger btn-xs" data-bkp-del="${esc(b.file)}">×</button>
            </div>
          </td>
        </tr>
      `).join('') : `<tr><td colspan="4" class="muted" style="text-align:center;padding:22px">No backups yet. Click "+ Create Backup Now".</td></tr>`;
    } catch (e) { toast(e.message, 'err'); }
  }

  function renderSiteCrons() {
    const site = sitesCache.find((x) => x.id === activeSiteID);
    const crons = (site && site.crons) || [];
    $('cp-cron-list').innerHTML = crons.length ? crons.map((j) => `
      <div class="check-row" style="flex-direction:column;align-items:stretch;gap:6px">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:8px">
          <div class="mono small" dir="ltr">
            <strong>${esc(j.name)}</strong>
            <span class="pill pill-info">every ${j.interval_min}m</span>
            ${j.last_status ? `<span class="pill ${j.last_status === 'ok' ? 'pill-ok' : 'pill-err'}">${esc(j.last_status.toUpperCase())}</span>` : ''}
          </div>
          <div class="row-actions">
            <button type="button" class="btn btn-primary btn-xs" data-cron-run="${esc(j.id)}">Run Now</button>
            <button type="button" class="btn btn-danger btn-xs" data-cron-del="${esc(j.id)}">×</button>
          </div>
        </div>
        <div class="mono small muted" dir="ltr">$ ${esc(j.command)}</div>
        ${j.last_output ? `<div class="mono small" dir="ltr" style="background:var(--surface-2);padding:6px 8px;border-radius:4px;white-space:pre-wrap">${esc(j.last_run)} · ${esc(j.last_output)}</div>` : ''}
      </div>
    `).join('') : `<div class="muted small">No scheduled cron jobs for this site.</div>`;
  }

  async function refreshSiteEnv() {
    if (!activeSiteID) return;
    try {
      const d = await api(`/api/sites/env?id=${encodeURIComponent(activeSiteID)}`);
      cpEnvPairs = d.pairs || [];
      renderEnvRows();
    } catch (e) { toast(e.message, 'err'); }
  }
  function renderEnvRows() {
    $('cp-env-list').innerHTML = cpEnvPairs.length ? cpEnvPairs.map((p, idx) => `
      <div class="cp-env-row">
        <input class="input input-sm mono env-k" dir="ltr" data-env-idx="${idx}" value="${esc(p.key)}" placeholder="API_KEY" />
        <input class="input input-sm mono env-v" dir="ltr" data-env-idx="${idx}" value="${esc(p.value)}" placeholder="secret_value" />
        <button type="button" class="btn btn-danger btn-xs" data-env-del="${idx}">×</button>
      </div>
    `).join('') : `<div class="muted small">No .env variables defined. Click "+ Add Variable".</div>`;
  }

  function renderSiteLogsTable() {
    const q = ($('cp-logs-filter') ? $('cp-logs-filter').value : '').trim().toLowerCase();
    const logs = q ? cpLogsCache.filter((l) => `${l.ip} ${l.method} ${l.path} ${l.status}`.toLowerCase().includes(q)) : cpLogsCache;
    $('cp-logs-tbody').innerHTML = logs.length ? logs.map((l) => {
      const cls = l.status >= 400 ? 'c-err' : l.status >= 300 ? 'c-warn' : 'c-ok';
      return `<tr class="mono small" dir="ltr">
        <td class="muted">${esc(l.at)}</td>
        <td>${esc(l.ip)} ${l.ip !== '127.0.0.1' && l.ip !== '::1' ? `<button type="button" class="btn btn-danger btn-xs" style="padding:1px 5px;font-size:10px" data-quick-ban="${esc(l.ip)}">Ban</button>` : ''}</td>
        <td><strong>${esc(l.method)}</strong></td>
        <td>${esc(l.path)}</td>
        <td class="${cls}">${l.status}</td>
        <td class="muted">${fmtBytes(l.bytes)}</td>
        <td class="muted">${l.ms}ms</td>
      </tr>`;
    }).join('') : `<tr><td colspan="7" class="muted" style="text-align:center;padding:22px">No requests recorded yet.</td></tr>`;
  }

  async function refreshSiteLogs() {
    if (!activeSiteID) return;
    try {
      const d = await api(`/api/sites/logs?id=${encodeURIComponent(activeSiteID)}`);
      cpLogsCache = d.logs || [];
      renderSiteLogsTable();
    } catch (e) { toast(e.message, 'err'); }
  }

  $('sites-list').addEventListener('click', async (e) => {
    const tgl = e.target.closest('[data-site-toggle]');
    if (tgl) {
      try {
        await api('/api/sites/toggle', { method: 'POST', body: JSON.stringify({ id: tgl.dataset.siteToggle, start: tgl.dataset.start === 'true' }) });
        toast(tgl.dataset.start === 'true' ? 'Site started' : 'Site stopped');
        loadSites();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const cpBtn = e.target.closest('[data-site-cpanel]');
    if (cpBtn) { openSiteCPanel(cpBtn.dataset.siteCpanel); return; }
    const zBtn = e.target.closest('[data-site-zip]');
    if (zBtn) {
      zipDeploySiteID = zBtn.dataset.siteZip;
      zipDeploySubDir = '';
      $('site-zip-input').click();
      return;
    }
    const dBtn = e.target.closest('[data-site-del]');
    if (dBtn) {
      const id = dBtn.dataset.siteDel;
      if (!confirm(`Delete hosted site "${id}" and its managed files?`)) return;
      try {
        await api('/api/sites/delete', { method: 'POST', body: JSON.stringify({ id, remove_files: true }) });
        toast('Site deleted');
        loadSites();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  $('vip-services-tbody').addEventListener('click', async (e) => {
    const b = e.target.closest('[data-vip-toggle]');
    if (!b) return;
    const [sid, id, en] = b.dataset.vipToggle.split(':');
    try {
      await api('/api/sites/vip/toggle', { method: 'POST', body: JSON.stringify({ server_id: Number(sid), service_id: Number(id), enabled: en === 'true' }) });
      toast('VIP service updated');
      loadSites();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('cp-ov-refresh').addEventListener('click', refreshSiteAnalytics);
  $('cp-quick-backup').addEventListener('click', async () => {
    try {
      const r = await api('/api/sites/backups/create', { method: 'POST', body: JSON.stringify({ id: activeSiteID }) });
      toast(`Backup created: ${r.file} (${fmtBytes(r.size)})`);
      refreshSiteBackups();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('cp-quick-maint').addEventListener('click', async () => {
    $('cp-maint').checked = !$('cp-maint').checked;
    try {
      await saveSiteCPanelUpdate();
      refreshSiteAnalytics();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('sf-search').addEventListener('input', refreshSiteFiles);
  $('sf-breadcrumbs').addEventListener('click', (e) => {
    const c = e.target.closest('[data-crumb]');
    if (!c) return;
    activeSiteDir = c.dataset.crumb;
    $('sf-search').value = '';
    refreshSiteFiles();
  });
  $('sf-up-btn').addEventListener('click', () => {
    const parts = activeSiteDir.split('/').filter(Boolean);
    parts.pop();
    activeSiteDir = parts.join('/');
    refreshSiteFiles();
  });
  $('sf-mkdir-btn').addEventListener('click', async () => {
    const name = prompt('New folder name (e.g. assets):');
    if (!name || !name.trim()) return;
    const path = activeSiteDir ? `${activeSiteDir}/${name.trim()}` : name.trim();
    try {
      await api('/api/sites/file/mkdir', { method: 'POST', body: JSON.stringify({ id: activeSiteID, path }) });
      toast(`Folder created: ${path}`);
      refreshSiteFiles();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('sf-newfile-btn').addEventListener('click', () => {
    const name = prompt('New filename (e.g. 404.html or robots.txt):');
    if (!name || !name.trim()) return;
    const path = activeSiteDir ? `${activeSiteDir}/${name.trim()}` : name.trim();
    activeFilePath = path;
    $('sf-editing-path').textContent = path;
    $('sf-editor').value = '';
    $('sf-editor').focus();
  });
  $('sf-compress-btn').addEventListener('click', async () => {
    const out = prompt('Archive filename:', activeSiteDir ? `${activeSiteDir.replace(/\//g, '-')}.zip` : `${activeSiteID}.zip`);
    if (!out || !out.trim()) return;
    try {
      const r = await api('/api/sites/file/zip', { method: 'POST', body: JSON.stringify({ id: activeSiteID, dir: activeSiteDir, output: out.trim() }) });
      toast(`Archive created: ${r.path}`);
      refreshSiteFiles();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('sf-zip-btn').addEventListener('click', () => {
    zipDeploySiteID = activeSiteID;
    zipDeploySubDir = activeSiteDir;
    $('site-zip-input').click();
  });

  $('sf-list').addEventListener('click', async (e) => {
    const item = e.target.closest('[data-sf-item]');
    if (item) {
      if (item.dataset.sfDir === '1') {
        activeSiteDir = item.dataset.sfItem;
        $('sf-search').value = '';
        refreshSiteFiles();
      } else {
        loadSiteFile(item.dataset.sfItem);
      }
      return;
    }
    const uz = e.target.closest('[data-sf-unzip]');
    if (uz) {
      if (!confirm(`Extract ${uz.dataset.sfUnzip} into current folder?`)) return;
      try {
        const r = await api('/api/sites/file/unzip', { method: 'POST', body: JSON.stringify({ id: activeSiteID, path: uz.dataset.sfUnzip, dir: activeSiteDir }) });
        toast(`Extracted ${r.files} files`);
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const cp = e.target.closest('[data-sf-copy]');
    if (cp) {
      const dst = prompt('Copy to path:', cp.dataset.sfCopy + '.bak');
      if (!dst || !dst.trim()) return;
      try {
        await api('/api/sites/file/copy', { method: 'POST', body: JSON.stringify({ id: activeSiteID, from: cp.dataset.sfCopy, to: dst.trim() }) });
        toast('Copied');
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const ch = e.target.closest('[data-sf-chmod]');
    if (ch) {
      const m = prompt(`Chmod ${ch.dataset.sfChmod} (octal e.g. 0644, 0755):`, ch.dataset.sfPerm || '0644');
      if (!m || !m.trim()) return;
      try {
        await api('/api/sites/file/chmod', { method: 'POST', body: JSON.stringify({ id: activeSiteID, path: ch.dataset.sfChmod, mode: m.trim() }) });
        toast(`Permissions updated to ${m.trim()}`);
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const rn = e.target.closest('[data-sf-ren]');
    if (rn) {
      const next = prompt('Rename / move to path:', rn.dataset.sfRen);
      if (!next || !next.trim() || next.trim() === rn.dataset.sfRen) return;
      try {
        await api('/api/sites/file/rename', { method: 'POST', body: JSON.stringify({ id: activeSiteID, from: rn.dataset.sfRen, to: next.trim() }) });
        toast('Renamed');
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const dl = e.target.closest('[data-sf-del]');
    if (dl) {
      if (!confirm(`Delete ${dl.dataset.sfDel}?`)) return;
      try {
        await api('/api/sites/file/delete', { method: 'POST', body: JSON.stringify({ id: activeSiteID, path: dl.dataset.sfDel }) });
        toast('Deleted');
        if (activeFilePath === dl.dataset.sfDel) { activeFilePath = ''; $('sf-editor').value = ''; $('sf-editing-path').textContent = 'Select a file to edit…'; }
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  $('sf-save-btn').addEventListener('click', async () => {
    if (!activeSiteID || !activeFilePath) { toast('Select or create a file first', 'err'); return; }
    try {
      await api('/api/sites/file/save', {
        method: 'POST',
        body: JSON.stringify({ id: activeSiteID, path: activeFilePath, content: $('sf-editor').value, is_base64: false }),
      });
      toast(`Saved ${activeFilePath}`);
      refreshSiteFiles();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('sf-upload').addEventListener('change', async (e) => {
    const file = e.target.files && e.target.files[0];
    if (!file || !activeSiteID) return;
    const reader = new FileReader();
    reader.onload = async () => {
      const b64 = String(reader.result || '').split(',')[1] || '';
      const targetPath = activeSiteDir ? `${activeSiteDir}/${file.name}` : file.name;
      try {
        await api('/api/sites/file/save', {
          method: 'POST',
          body: JSON.stringify({ id: activeSiteID, path: targetPath, content: b64, is_base64: true }),
        });
        toast(`Uploaded ${targetPath}`);
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      e.target.value = '';
    };
    reader.readAsDataURL(file);
  });

  async function saveSiteCPanelUpdate() {
    if (!activeSiteID) return;
    const site = sitesCache.find((x) => x.id === activeSiteID) || {};
    const r = await api('/api/sites/update', {
      method: 'POST',
      body: JSON.stringify({
        id: activeSiteID,
        name: site.name,
        mode: $('cp-mode').value,
        proxy_target: $('cp-proxy-target').value.trim(),
        use_tls: $('cp-tls').checked,
        bind_ip: $('cp-bind-ip').value.trim(),
        port: Number($('cp-port').value || 0),
        root_dir: $('cp-root-dir').value.trim(),
        index_file: $('cp-index-file').value.trim(),
        error_404: $('cp-error-404').value.trim(),
        auto_index: $('cp-autoindex').checked,
        maintenance: $('cp-maint').checked,
        enable_gzip: $('cp-gzip').checked,
        rate_limit_rpm: Number($('cp-ratelimit').value || 0),
        allowed_ips: $('cp-allowed-ips').value.trim(),
        custom_headers: parseHeadersText($('cp-headers').value),
        routes: cpRoutes,
        basic_user: $('cp-auth-user').value.trim(),
        basic_pass: $('cp-auth-pass').value,
        clear_basic_auth: $('cp-clear-auth').checked,
      }),
    });
    const sch = r.site.use_tls ? 'https' : 'http';
    const newUrl = `${sch}://${r.site.bind_ip}:${r.site.port}`;
    $('sf-root').textContent = `${newUrl}  ·  ${r.site.root_dir}`;
    $('cp-open-url').href = newUrl;
    toast(`Site updated & listening on ${newUrl}`);
    await loadSites();
    refreshSiteFiles();
  }

  $('cp-net-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try { await saveSiteCPanelUpdate(); } catch (err) { toast(err.message, 'err'); }
  });

  $('cpr-add-btn').addEventListener('click', () => {
    const prefix = $('cpr-prefix').value.trim();
    const target = $('cpr-target').value.trim();
    if (!prefix || !target) return;
    cpRoutes.push({ prefix, action: $('cpr-action').value, target });
    $('cpr-prefix').value = '';
    $('cpr-target').value = '';
    renderCPRoutes();
  });
  $('cpr-list').addEventListener('click', (e) => {
    const b = e.target.closest('[data-cpr-del]');
    if (!b) return;
    cpRoutes.splice(Number(b.dataset.cprDel), 1);
    renderCPRoutes();
  });
  $('cpr-save-btn').addEventListener('click', async () => {
    try { await saveSiteCPanelUpdate(); } catch (err) { toast(err.message, 'err'); }
  });

  // Backups handlers
  $('cp-bkp-create').addEventListener('click', async () => {
    try {
      const r = await api('/api/sites/backups/create', { method: 'POST', body: JSON.stringify({ id: activeSiteID }) });
      toast(`Snapshot created: ${r.file}`);
      refreshSiteBackups();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('cp-bkp-tbody').addEventListener('click', async (e) => {
    const rs = e.target.closest('[data-bkp-restore]');
    if (rs) {
      if (!confirm(`Restore backup ${rs.dataset.bkpRestore} into site root?`)) return;
      try {
        const r = await api('/api/sites/backups/restore', { method: 'POST', body: JSON.stringify({ id: activeSiteID, file: rs.dataset.bkpRestore }) });
        toast(`Restored ${r.files} files`);
        refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      return;
    }
    const dl = e.target.closest('[data-bkp-del]');
    if (dl) {
      if (!confirm(`Delete backup ${dl.dataset.bkpDel}?`)) return;
      try {
        await api('/api/sites/backups/delete', { method: 'POST', body: JSON.stringify({ id: activeSiteID, file: dl.dataset.bkpDel }) });
        toast('Backup deleted');
        refreshSiteBackups();
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  // Cron Jobs handlers
  $('cp-cron-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      const r = await api('/api/sites/cron/save', {
        method: 'POST',
        body: JSON.stringify({
          id: activeSiteID,
          name: $('cpc-name').value.trim(),
          interval_min: Number($('cpc-min').value || 60),
          command: $('cpc-cmd').value.trim(),
          enabled: true,
        }),
      });
      const site = sitesCache.find((x) => x.id === activeSiteID);
      if (site) site.crons = r.crons || [];
      $('cpc-name').value = '';
      $('cpc-cmd').value = '';
      renderSiteCrons();
      toast('Cron job scheduled');
    } catch (err) { toast(err.message, 'err'); }
  });
  $('cp-cron-list').addEventListener('click', async (e) => {
    const runBtn = e.target.closest('[data-cron-run]');
    if (runBtn) {
      runBtn.disabled = true;
      try {
        const r = await api('/api/sites/cron/run', { method: 'POST', body: JSON.stringify({ id: activeSiteID, job_id: runBtn.dataset.cronRun }) });
        toast(r.ok ? 'Cron executed OK' : 'Cron failed', r.ok ? 'ok' : 'err');
        await loadSites();
        renderSiteCrons();
      } catch (err) { toast(err.message, 'err'); }
      finally { runBtn.disabled = false; }
      return;
    }
    const delBtn = e.target.closest('[data-cron-del]');
    if (delBtn) {
      try {
        const r = await api('/api/sites/cron/delete', { method: 'POST', body: JSON.stringify({ id: activeSiteID, job_id: delBtn.dataset.cronDel }) });
        const site = sitesCache.find((x) => x.id === activeSiteID);
        if (site) site.crons = r.crons || [];
        renderSiteCrons();
        toast('Cron job removed');
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  // .env Secrets handlers
  $('cp-env-add').addEventListener('click', () => {
    cpEnvPairs.push({ key: '', value: '' });
    renderEnvRows();
  });
  $('cp-env-list').addEventListener('input', (e) => {
    const idx = Number(e.target.dataset.envIdx);
    if (Number.isNaN(idx) || !cpEnvPairs[idx]) return;
    if (e.target.classList.contains('env-k')) cpEnvPairs[idx].key = e.target.value;
    if (e.target.classList.contains('env-v')) cpEnvPairs[idx].value = e.target.value;
  });
  $('cp-env-list').addEventListener('click', (e) => {
    const b = e.target.closest('[data-env-del]');
    if (!b) return;
    cpEnvPairs.splice(Number(b.dataset.envDel), 1);
    renderEnvRows();
  });
  $('cp-env-save').addEventListener('click', async () => {
    try {
      await api('/api/sites/env/save', { method: 'POST', body: JSON.stringify({ id: activeSiteID, pairs: cpEnvPairs }) });
      toast('.env saved (0600 · HTTP blocked)');
      refreshSiteEnv();
    } catch (err) { toast(err.message, 'err'); }
  });

  // Access Logs handlers
  $('cp-logs-refresh').addEventListener('click', refreshSiteLogs);
  $('cp-logs-filter').addEventListener('input', renderSiteLogsTable);
  $('cp-logs-clear').addEventListener('click', async () => {
    try {
      await api('/api/sites/logs/clear', { method: 'POST', body: JSON.stringify({ id: activeSiteID }) });
      cpLogsCache = [];
      renderSiteLogsTable();
      toast('Access logs cleared');
    } catch (err) { toast(err.message, 'err'); }
  });
  $('cp-logs-export').addEventListener('click', () => {
    const rows = ['time,ip,method,path,status,bytes,ms', ...cpLogsCache.map((l) => `${l.at},${l.ip},${l.method},"${String(l.path).replace(/"/g, '""')}",${l.status},${l.bytes},${l.ms}`)];
    const blob = new Blob([rows.join('\n')], { type: 'text/csv;charset=utf-8' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = `${activeSiteID}-access-logs.csv`;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  });

  // --- PRO FEATURES (SPLIT-TUNNELING, KILL SWITCH, 2FA, API KEYS, CLIENT EXPORT/QR, MULTI-HOP, APP INSIGHTS) ---

  // 1. Split-Tunneling
  let splitRules = [];
  async function loadSplit() {
    try {
      const d = await api('/api/split');
      const c = d.config || {};
      $('sp-adblock').checked = !!c.adblock;
      $('sp-lan').checked = c.bypass_lan !== false;
      $('sp-ir').checked = !!c.bypass_ir;
      splitRules = c.rules || [];
      renderSplitRules();
    } catch (e) { toast(e.message, 'err'); }
  }
  function renderSplitRules() {
    $('sp-rules-list').innerHTML = splitRules.length ? splitRules.map((r, idx) => {
      const cls = r.action === 'block' ? 'pill-err' : r.action === 'direct' ? 'pill-ok' : 'pill-info';
      return `<div class="check-row">
        <div class="mono small" dir="ltr"><span class="tag">${esc(r.kind)}</span> <strong>${esc(r.value)}</strong></div>
        <div class="row-actions">
          <span class="pill ${cls}">${esc(r.action.toUpperCase())}</span>
          <button type="button" class="btn btn-danger btn-xs" data-sp-del="${idx}">×</button>
        </div>
      </div>`;
    }).join('') : `<div class="muted small">No custom split rules yet.</div>`;
  }
  $('btn-sp-add').addEventListener('click', () => {
    const val = $('sp-val').value.trim();
    if (!val) return;
    splitRules.push({ kind: $('sp-kind').value, value: val, action: $('sp-act').value });
    $('sp-val').value = '';
    renderSplitRules();
  });
  $('sp-rules-list').addEventListener('click', (e) => {
    const b = e.target.closest('[data-sp-del]');
    if (!b) return;
    splitRules.splice(Number(b.dataset.spDel), 1);
    renderSplitRules();
  });
  $('btn-split-save').addEventListener('click', async () => {
    try {
      const r = await api('/api/split/save', {
        method: 'POST',
        body: JSON.stringify({
          adblock: $('sp-adblock').checked,
          bypass_lan: $('sp-lan').checked,
          bypass_ir: $('sp-ir').checked,
          rules: splitRules,
        }),
      });
      toast('Split rules compiled: ' + r.overlay_path);
    } catch (e) { toast(e.message, 'err'); }
  });

  // 2. Kill Switch & DNS/IPv6 Leak Check
  let ksActive = false;
  async function loadLeaks() {
    try {
      const d = await api('/api/opsec/leaks');
      ksActive = !!d.killswitch_active;
      $('ks-pill').className = `pill ${ksActive ? 'pill-ok' : 'pill-muted'}`;
      $('ks-pill').textContent = ksActive ? 'ARMED (nftables)' : 'OFF';
      $('btn-ks-toggle').textContent = ksActive ? 'Disable Kill Switch' : 'Enable Kill Switch';
      $('btn-ks-toggle').className = `btn btn-sm ${ksActive ? 'btn-secondary' : 'btn-danger'}`;
      $('leak-summary').innerHTML = `
        <div class="kv-row"><span class="muted">IPv6 Leak Protection</span><span class="pill ${d.ipv6_disabled ? 'pill-ok' : 'pill-warn'}">${d.ipv6_disabled ? 'IPv6 Disabled' : 'IPv6 Active'}</span></div>
        <div class="kv-row"><span class="muted">System DNS Resolvers</span><span class="mono small" dir="ltr">${esc((d.dns_servers || []).join(', ') || '—')}</span></div>
        <div class="kv-row"><span class="muted">Allowed VPN Endpoint</span><span class="mono small" dir="ltr">${esc(d.active_vpn_host || 'None (disconnected)')}</span></div>
        <div class="kv-row"><span class="muted">Ruleset File</span><span class="mono small muted" dir="ltr">${esc(d.ruleset_path || '')}</span></div>
      `;
      $('ks-ruleset').textContent = d.ruleset || '';
    } catch (e) { console.error(e); }
  }
  $('btn-ks-toggle').addEventListener('click', async () => {
    try {
      await api('/api/opsec/killswitch', { method: 'POST', body: JSON.stringify({ enable: !ksActive }) });
      toast(!ksActive ? 'Kill Switch armed' : 'Kill Switch disabled');
      loadLeaks();
    } catch (e) { toast(e.message, 'err'); }
  });

  // 3. TOTP 2FA & API Keys
  let pendingTOTPSecret = '';
  async function load2FAAndKeys() {
    try {
      const [s2, ks] = await Promise.all([api('/api/auth/2fa/status'), api('/api/auth/keys')]);
      const en = !!s2.enabled;
      $('totp-status-pill').className = `pill ${en ? 'pill-ok' : 'pill-muted'}`;
      $('totp-status-pill').textContent = en ? 'ENABLED' : 'OFF';
      $('btn-totp-setup').classList.toggle('hidden', en);
      $('btn-totp-disable').classList.toggle('hidden', !en);
      if (en) $('totp-setup-area').classList.add('hidden');

      const keys = ks.keys || [];
      $('keys-list').innerHTML = keys.length ? keys.map((k) => `
        <div class="check-row">
          <div>
            <div style="font-weight:600">${esc(k.name)} <span class="pill ${k.role === 'admin' ? 'pill-warn' : 'pill-info'}">${esc(k.role)}</span></div>
            <div class="mono small muted" dir="ltr">${esc(k.prefix)}</div>
          </div>
          <button type="button" class="btn btn-danger btn-xs" data-key-revoke="${esc(k.id)}">Revoke</button>
        </div>
      `).join('') : `<div class="muted small">No API keys created.</div>`;
    } catch (e) { console.error(e); }
  }
  $('btn-totp-setup').addEventListener('click', async () => {
    try {
      const d = await api('/api/auth/2fa/setup', { method: 'POST' });
      pendingTOTPSecret = d.secret;
      $('totp-qr').innerHTML = d.qr_svg || '';
      $('totp-secret-txt').textContent = 'Secret: ' + d.secret;
      $('totp-setup-area').classList.remove('hidden');
    } catch (e) { toast(e.message, 'err'); }
  });
  $('btn-totp-enable').addEventListener('click', async () => {
    try {
      await api('/api/auth/2fa/enable', { method: 'POST', body: JSON.stringify({ secret: pendingTOTPSecret, code: $('totp-verify-code').value.trim() }) });
      toast('2FA TOTP enabled');
      $('totp-verify-code').value = '';
      load2FAAndKeys();
    } catch (e) { toast(e.message, 'err'); }
  });
  $('btn-totp-disable').addEventListener('click', async () => {
    const pw = prompt('Enter current password to disable 2FA:');
    if (!pw) return;
    try {
      await api('/api/auth/2fa/disable', { method: 'POST', body: JSON.stringify({ password: pw }) });
      toast('2FA disabled');
      load2FAAndKeys();
    } catch (e) { toast(e.message, 'err'); }
  });
  $('btn-key-create').addEventListener('click', async () => {
    const name = $('key-name').value.trim();
    if (!name) return;
    try {
      const r = await api('/api/auth/keys/create', { method: 'POST', body: JSON.stringify({ name, role: $('key-role').value }) });
      $('key-created-box').textContent = 'Bearer token (shown once): ' + r.key;
      $('key-created-box').classList.remove('hidden');
      $('key-name').value = '';
      load2FAAndKeys();
    } catch (e) { toast(e.message, 'err'); }
  });
  $('keys-list').addEventListener('click', async (e) => {
    const b = e.target.closest('[data-key-revoke]');
    if (!b || !confirm('Revoke this API key?')) return;
    try {
      await api('/api/auth/keys/revoke', { method: 'POST', body: JSON.stringify({ id: b.dataset.keyRevoke }) });
      toast('API key revoked');
      load2FAAndKeys();
    } catch (err) { toast(err.message, 'err'); }
  });

  // 4. Access Client Export & QR
  let exportFilename = 'client.conf';
  $('access-list').addEventListener('click', async (e) => {
    const expBtn = e.target.closest('[data-cli-exp]');
    if (!expBtn) return;
    const [sid, cid] = expBtn.dataset.cliExp.split(':');
    try {
      const d = await api(`/api/access/client/export?server_id=${sid}&client_id=${cid}`);
      exportFilename = d.filename || 'client.conf';
      $('exp-title').textContent = `${d.protocol} · ${exportFilename}`;
      $('exp-conf').value = d.config || '';
      if (d.qr_svg) {
        $('exp-qr').innerHTML = d.qr_svg;
        $('exp-qr').classList.remove('hidden');
      } else {
        $('exp-qr').classList.add('hidden');
      }
      $('export-modal').classList.remove('hidden');
    } catch (err) { toast(err.message, 'err'); }
  });
  $('exp-download').addEventListener('click', () => {
    const blob = new Blob([$('exp-conf').value], { type: 'text/plain;charset=utf-8' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = exportFilename;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  });

  // 5. Smart Multi-Proxy Builder (URLTest / Multi-Hop Chain)
  $('btn-compose-open').addEventListener('click', async () => {
    if (!state.profiles.length) await loadProfiles();
    $('cmp-profiles').innerHTML = state.profiles.map((p) => `
      <label class="check-row" style="cursor:pointer">
        <span><input type="checkbox" value="${esc(p.name)}" class="cmp-cb" /> <strong>${esc(p.title || p.name)}</strong> <span class="tag mono">${esc(p.kind)}</span></span>
        <span class="mono small muted">${esc(p.ping || '—')}</span>
      </label>
    `).join('');
    $('compose-modal').classList.remove('hidden');
    $('cmp-name').focus();
  });
  $('compose-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const picked = Array.from(document.querySelectorAll('.cmp-cb:checked')).map((c) => c.value);
    try {
      await api('/api/profiles/compose', {
        method: 'POST',
        body: JSON.stringify({ name: $('cmp-name').value.trim(), mode: $('cmp-mode').value, profiles: picked }),
      });
      toast('Composite profile created & validated!');
      $('compose-modal').classList.add('hidden');
      $('compose-form').reset();
      loadProfiles();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  });

  // 6. Live Per-App Insights (bpftrace)
  async function loadInsights() {
    try {
      const day = $('ins-day').value;
      const d = await api('/api/insights' + (day ? `?day=${encodeURIComponent(day)}` : ''));
      if (!$('ins-day').value && d.day) $('ins-day').value = d.day;
      const live = d.status === 'LIVE';
      $('ins-status-pill').className = `pill ${live ? 'pill-ok' : 'pill-muted'}`;
      $('ins-status-pill').innerHTML = `<span class="dot"></span>${esc(d.status)}`;
      $('ins-tot-rx').textContent = fmtBytes(d.total_rx || 0);
      $('ins-tot-tx').textContent = fmtBytes(d.total_tx || 0);
      const apps = d.apps || [];
      const peak = Math.max(1, ...apps.map((a) => a.total));
      $('insights-tbody').innerHTML = apps.length ? apps.map((a) => {
        const pct = Math.min(100, (a.total / peak) * 100);
        return `<tr>
          <td><strong class="mono">${esc(a.name)}</strong></td>
          <td class="mono small c-info" dir="ltr">${fmtBytes(a.down)}/s</td>
          <td class="mono small c-sec" dir="ltr">${fmtBytes(a.up)}/s</td>
          <td class="mono small muted" dir="ltr">↓ ${fmtBytes(a.rx)} · ↑ ${fmtBytes(a.tx)}</td>
          <td style="min-width:160px">
            <div style="display:flex;align-items:center;gap:8px">
              <div class="bar-track" style="flex:1"><div class="bar-fill" style="width:${pct.toFixed(1)}%"></div></div>
              <span class="mono small" dir="ltr">${fmtBytes(a.total)}</span>
            </div>
          </td>
        </tr>`;
      }).join('') : `<tr><td colspan="5" class="muted" style="text-align:center;padding:28px">No application traffic recorded for this day.</td></tr>`;
    } catch (e) { toast(e.message, 'err'); }
  }
  let zipDeploySiteID = '';
  let zipDeploySubDir = '';
  $('site-zip-input').addEventListener('change', (e) => {
    const file = e.target.files && e.target.files[0];
    if (!file || !zipDeploySiteID) return;
    const reader = new FileReader();
    reader.onload = async () => {
      const b64 = String(reader.result || '').split(',')[1] || '';
      try {
        const r = await api('/api/sites/upload-zip', {
          method: 'POST',
          body: JSON.stringify({ id: zipDeploySiteID, dir: zipDeploySubDir, data_base64: b64 }),
        });
        toast(`Zip deployed (${r.files} files extracted)`);
        loadSites();
        if (activeSiteID === zipDeploySiteID) refreshSiteFiles();
      } catch (err) { toast(err.message, 'err'); }
      e.target.value = '';
    };
    reader.readAsDataURL(file);
  });

  // 7. Smart Alerts (Telegram / Webhook / Gotify)
  async function loadAlerts() {
    try {
      const d = await api('/api/alerts');
      $('al-enabled').checked = !!d.enabled;
      $('al-tg-token').value = '';
      $('al-tg-token').placeholder = d.has_telegram_token ? '(saved — leave blank to keep)' : '123456:ABC-DEF...';
      $('al-tg-chat').value = d.telegram_chat_id || '';
      $('al-webhook').value = d.webhook_url || '';
      $('al-gotify-url').value = d.gotify_url || '';
      $('al-gotify-token').value = '';
      $('al-gotify-token').placeholder = d.has_gotify_token ? '(saved — leave blank to keep)' : 'App token';
      $('al-on-panic').checked = d.on_panic !== false;
      $('al-on-brute').checked = d.on_brute_force !== false;
      $('al-on-vpn').checked = !!d.on_vpn_change;
      $('al-on-site').checked = !!d.on_site_change;
      $('alerts-status-pill').className = `pill ${d.enabled ? 'pill-ok' : 'pill-muted'}`;
      $('alerts-status-pill').textContent = d.enabled ? 'ACTIVE' : 'OFF';
    } catch (e) { console.error(e); }
  }

  $('alerts-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/alerts/save', {
        method: 'POST',
        body: JSON.stringify({
          enabled: $('al-enabled').checked,
          telegram_token: $('al-tg-token').value.trim(),
          telegram_chat_id: $('al-tg-chat').value.trim(),
          webhook_url: $('al-webhook').value.trim(),
          gotify_url: $('al-gotify-url').value.trim(),
          gotify_token: $('al-gotify-token').value.trim(),
          on_panic: $('al-on-panic').checked,
          on_brute_force: $('al-on-brute').checked,
          on_vpn_change: $('al-on-vpn').checked,
          on_site_change: $('al-on-site').checked,
        }),
      });
      toast('Alert settings saved');
      loadAlerts();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('btn-alerts-test').addEventListener('click', async () => {
    $('btn-alerts-test').disabled = true;
    try {
      const r = await api('/api/alerts/test', { method: 'POST' });
      toast(r.message || 'Test alert sent');
    } catch (err) { toast(err.message, 'err'); }
    finally { $('btn-alerts-test').disabled = false; }
  });

  // 8. Docker Studio
  async function loadDocker() {
    try {
      const d = await api('/api/docker');
      const ok = !!d.available;
      $('dk-status-pill').className = `pill ${ok ? 'pill-ok' : 'pill-warn'}`;
      $('dk-status-pill').textContent = ok ? `CONNECTED (${(d.containers || []).length})` : 'UNAVAILABLE';
      $('dk-hint').textContent = ok ? '' : (d.hint || d.error || '');
      const cs = d.containers || [];
      $('dk-containers-tbody').innerHTML = cs.length ? cs.map((c) => {
        const up = c.state === 'running';
        return `<tr>
          <td><strong class="mono">${esc(c.name)}</strong><div class="mono small muted">${esc(c.id.slice(0, 12))}</div></td>
          <td class="mono small" dir="ltr">${esc(c.image)}</td>
          <td><span class="pill ${up ? 'pill-ok' : 'pill-muted'}">${esc(c.state || 'unknown')}</span><div class="small muted">${esc(c.status)}</div></td>
          <td class="mono small" dir="ltr">${esc(c.ports || '—')}</td>
          <td class="mono small muted" dir="ltr">${c.cpu ? `${esc(c.cpu)} · ${esc(c.mem)}` : '—'}</td>
          <td class="col-actions">
            <div class="row-actions">
              <button type="button" class="btn ${up ? 'btn-secondary' : 'btn-primary'} btn-xs" data-dk-act="${up ? 'stop' : 'start'}" data-dk-id="${esc(c.name)}">${up ? 'Stop' : 'Start'}</button>
              <button type="button" class="btn btn-secondary btn-xs" data-dk-act="restart" data-dk-id="${esc(c.name)}">Restart</button>
              <button type="button" class="btn btn-secondary btn-xs" data-dk-logs="${esc(c.name)}">Logs</button>
              ${c.host_port ? `<button type="button" class="btn btn-primary btn-xs" data-dk-pub="${esc(c.name)}" data-dk-port="${esc(c.host_port)}">Publish Site</button>` : ''}
            </div>
          </td>
        </tr>`;
      }).join('') : `<tr><td colspan="6" class="muted" style="text-align:center;padding:24px">${ok ? 'No Docker containers found.' : esc(d.error || 'Docker daemon not accessible.')}</td></tr>`;

      const nets = d.networks || [];
      $('dk-nets-tbody').innerHTML = nets.length ? nets.map((n) => `
        <tr class="mono small" dir="ltr">
          <td><strong>${esc(n.name)}</strong></td>
          <td><span class="tag">${esc(n.driver)}</span></td>
          <td class="muted">${esc(n.scope)}</td>
          <td class="muted">${esc(n.id.slice(0, 12))}</td>
        </tr>
      `).join('') : `<tr><td colspan="4" class="muted" style="text-align:center;padding:18px">No networks</td></tr>`;
    } catch (e) { toast(e.message, 'err'); }
  }
  $('btn-dk-refresh').addEventListener('click', loadDocker);
  $('dk-containers-tbody').addEventListener('click', async (e) => {
    const act = e.target.closest('[data-dk-act]');
    if (act) {
      act.disabled = true;
      try {
        const r = await api('/api/docker/action', { method: 'POST', body: JSON.stringify({ id: act.dataset.dkId, action: act.dataset.dkAct }) });
        toast(r.message || 'Done');
        loadDocker();
      } catch (err) { toast(err.message, 'err'); }
      finally { act.disabled = false; }
      return;
    }
    const lg = e.target.closest('[data-dk-logs]');
    if (lg) {
      $('dk-logs-title').textContent = `Logs · ${lg.dataset.dkLogs}`;
      $('dk-logs-box').textContent = 'Loading…';
      try {
        const r = await api(`/api/docker/logs?id=${encodeURIComponent(lg.dataset.dkLogs)}`);
        $('dk-logs-box').textContent = (r.lines || []).join('\n') || '(empty)';
      } catch (err) { $('dk-logs-box').textContent = err.message; }
      return;
    }
    const pub = e.target.closest('[data-dk-pub]');
    if (pub) {
      const tls = confirm(`Publish container "${pub.dataset.dkPub}" (port ${pub.dataset.dkPort}) as a LINKA cPanel Reverse Proxy?\nOK = HTTPS, Cancel = HTTP`);
      try {
        const r = await api('/api/docker/publish', {
          method: 'POST',
          body: JSON.stringify({ name: pub.dataset.dkPub, host_port: pub.dataset.dkPort, use_tls: tls }),
        });
        toast(`Published on ${r.site.bind_ip}:${r.site.port}`);
        loadSites();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  // 9. Internal DNS & Ad Sinkhole
  async function loadDNS() {
    try {
      const d = await api('/api/dns');
      const c = d.config || {};
      const st = d.stats || {};
      $('dns-status-pill').className = `pill ${d.running ? 'pill-ok' : 'pill-muted'}`;
      $('dns-status-pill').textContent = d.running ? `RUNNING · ${c.bind_addr}` : (d.error ? 'ERROR' : 'STOPPED');
      $('dns-kpis').innerHTML = `
        <div class="kpi-box"><div class="kpi-val mono">${st.total || 0}</div><div class="kpi-lbl">Total Queries</div></div>
        <div class="kpi-box"><div class="kpi-val c-ok mono">${st.local || 0}</div><div class="kpi-lbl">Local .lan Hits</div></div>
        <div class="kpi-box"><div class="kpi-val c-err mono">${st.blocked || 0}</div><div class="kpi-lbl">Ads Blocked</div></div>
        <div class="kpi-box"><div class="kpi-val c-info mono">${st.forwarded || 0}</div><div class="kpi-lbl">Forwarded</div></div>
      `;
      $('dns-enabled').checked = !!c.enabled;
      $('dns-bind').value = c.bind_addr || '0.0.0.0:1053';
      $('dns-upstream').value = c.upstream || '1.1.1.1:53';
      $('dns-adblock').checked = c.adblock !== false;
      $('dns-autosites').checked = c.auto_sites !== false;
      $('dns-records').value = (c.records || []).map((r) => `${r.domain} = ${r.ip}`).join('\n');
      $('dns-blocked').value = (c.blocked || []).join('\n');
      const autos = (d.auto_records || []).map((r) => `${r.domain}→${r.ip}`).join(', ');
      $('dns-auto-note').textContent = autos ? `Auto-synced sites: ${autos}` : `Sinkhole active (${d.sinkhole_size || 0} domains)`;

      const logs = d.logs || [];
      $('dns-logs-tbody').innerHTML = logs.length ? logs.map((l) => {
        const cls = l.action === 'blocked' ? 'pill-err' : l.action === 'local' ? 'pill-ok' : 'pill-info';
        return `<tr class="mono small" dir="ltr">
          <td class="muted">${esc(l.at)}</td>
          <td>${esc(l.client)}</td>
          <td><strong>${esc(l.domain)}</strong></td>
          <td><span class="pill ${cls}">${esc(l.action)}</span></td>
          <td class="muted">${esc(l.answer)}</td>
          <td class="muted">${l.ms}ms</td>
        </tr>`;
      }).join('') : `<tr><td colspan="6" class="muted" style="text-align:center;padding:22px">No DNS queries received yet.</td></tr>`;
    } catch (e) { toast(e.message, 'err'); }
  }
  $('btn-dns-refresh').addEventListener('click', loadDNS);
  $('dns-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const records = $('dns-records').value.split('\n').map((ln) => {
      const [dom, ip] = ln.split('=').map((x) => (x || '').trim());
      return dom && ip ? { domain: dom, ip } : null;
    }).filter(Boolean);
    const blocked = $('dns-blocked').value.split('\n').map((x) => x.trim()).filter(Boolean);
    try {
      await api('/api/dns/save', {
        method: 'POST',
        body: JSON.stringify({
          enabled: $('dns-enabled').checked,
          bind_addr: $('dns-bind').value.trim(),
          upstream: $('dns-upstream').value.trim(),
          adblock: $('dns-adblock').checked,
          auto_sites: $('dns-autosites').checked,
          records,
          blocked,
        }),
      });
      toast('DNS settings saved & applied');
      loadDNS();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('btn-dns-test').addEventListener('click', async () => {
    const dom = $('dns-test-dom').value.trim();
    if (!dom) return;
    try {
      const r = await api('/api/dns/test', { method: 'POST', body: JSON.stringify({ domain: dom }) });
      toast(`${r.domain} → [${r.action.toUpperCase()}] ${r.answer}`);
    } catch (err) { toast(err.message, 'err'); }
  });

  // 10. Interactive Server Firewall & 1-Click IP Ban
  let fwRules = [];
  async function loadFirewall() {
    try {
      const d = await api('/api/firewall');
      $('fw-nft-pill').className = `pill ${d.nft_applied ? 'pill-ok' : 'pill-info'}`;
      $('fw-nft-pill').textContent = d.nft_applied ? 'KERNEL nftables ACTIVE' : 'HTTP + nftables READY';
      $('fw-nft-note').textContent = d.nft_note || '';
      const banned = d.banned || [];
      $('fw-banned-list').innerHTML = banned.length ? banned.map((b) => `
        <div class="check-row">
          <div class="mono small" dir="ltr">
            <strong class="c-err">${esc(b.ip)}</strong>
            <span class="muted">· ${esc(b.reason)} (${esc(b.at)})</span>
          </div>
          <button type="button" class="btn btn-secondary btn-xs" data-fw-unban="${esc(b.ip)}">Unban</button>
        </div>
      `).join('') : `<div class="muted small">No IPs currently banned.</div>`;

      fwRules = d.rules || [];
      renderFWRules();

      const ports = d.ports || [];
      $('fw-ports-tbody').innerHTML = ports.length ? ports.map((p) => `
        <tr class="mono small" dir="ltr">
          <td><span class="tag">${esc(p.proto)}</span></td>
          <td>${esc(p.address)}</td>
          <td class="c-info"><strong>:${esc(p.port)}</strong></td>
          <td class="muted">${esc(p.process || '—')}</td>
        </tr>
      `).join('') : `<tr><td colspan="4" class="muted" style="text-align:center;padding:18px">No listening sockets</td></tr>`;
      $('fw-ruleset').textContent = d.ruleset || '';
    } catch (e) { toast(e.message, 'err'); }
  }
  function renderFWRules() {
    $('fw-rules-list').innerHTML = fwRules.length ? fwRules.map((r, i) => `
      <div class="check-row">
        <div class="mono small" dir="ltr">
          <span class="pill ${r.action === 'accept' ? 'pill-ok' : 'pill-err'}">${esc(r.action.toUpperCase())}</span>
          <strong>${esc(r.proto.toUpperCase())} :${r.port}</strong>
          <span class="muted">${esc(r.note || '')}</span>
        </div>
        <button type="button" class="btn btn-danger btn-xs" data-fwr-del="${i}">×</button>
      </div>
    `).join('') : `<div class="muted small">No custom port rules.</div>`;
  }
  $('btn-fw-refresh').addEventListener('click', loadFirewall);
  $('fw-ban-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/firewall/ban', {
        method: 'POST',
        body: JSON.stringify({ ip: $('fw-ban-ip').value.trim(), reason: $('fw-ban-reason').value.trim() || 'Manual ban' }),
      });
      toast('IP banned');
      $('fw-ban-ip').value = '';
      $('fw-ban-reason').value = '';
      loadFirewall();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('fw-banned-list').addEventListener('click', async (e) => {
    const b = e.target.closest('[data-fw-unban]');
    if (!b) return;
    try {
      await api('/api/firewall/unban', { method: 'POST', body: JSON.stringify({ ip: b.dataset.fwUnban }) });
      toast('IP unbanned');
      loadFirewall();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('btn-fwr-add').addEventListener('click', () => {
    const port = Number($('fwr-port').value || 0);
    if (port < 1 || port > 65535) return;
    fwRules.push({ proto: $('fwr-proto').value, port, action: $('fwr-act').value, note: $('fwr-note').value.trim() });
    $('fwr-port').value = '';
    $('fwr-note').value = '';
    renderFWRules();
  });
  $('fw-rules-list').addEventListener('click', (e) => {
    const b = e.target.closest('[data-fwr-del]');
    if (!b) return;
    fwRules.splice(Number(b.dataset.fwrDel), 1);
    renderFWRules();
  });
  $('btn-fwr-save').addEventListener('click', async () => {
    try {
      await api('/api/firewall/rules', { method: 'POST', body: JSON.stringify({ rules: fwRules }) });
      toast('Firewall ruleset compiled');
      loadFirewall();
    } catch (err) { toast(err.message, 'err'); }
  });
  // 1-Click Quick Ban from cPanel Access Logs
  $('cp-logs-tbody').addEventListener('click', async (e) => {
    const b = e.target.closest('[data-quick-ban]');
    if (!b || !confirm(`Ban IP ${b.dataset.quickBan} immediately?`)) return;
    try {
      await api('/api/firewall/ban', { method: 'POST', body: JSON.stringify({ ip: b.dataset.quickBan, reason: `Banned from site ${activeSiteID} logs` }) });
      toast(`IP ${b.dataset.quickBan} banned`);
    } catch (err) { toast(err.message, 'err'); }
  });

  // 11. Built-in Uptime Monitor (Uptime Kuma Style)
  async function loadUptime() {
    try {
      const d = await api('/api/uptime');
      const list = d.monitors || [];
      $('uptime-list').innerHTML = list.length ? list.map((m) => {
        const up = m.last_ok === true;
        const down = m.last_ok === false;
        const cls = up ? 'pill-ok' : down ? 'pill-err' : 'pill-muted';
        const lbl = up ? 'UP' : down ? 'DOWN' : 'PENDING';
        const beats = m.beats || [];
        const bars = Array.from({ length: 32 }, (_, idx) => {
          const b = beats[beats.length - 32 + idx];
          if (!b) return `<span class="beat-bar" title="no data"></span>`;
          return `<span class="beat-bar ${b.ok ? 'ok' : 'fail'}" title="${esc(b.at)} · ${b.ok ? b.ms + 'ms' : esc(b.err || 'fail')}"></span>`;
        }).join('');
        return `<div class="panel">
          <div class="panel-head">
            <div>
              <h3 class="panel-title">${esc(m.name)} <span class="tag mono">${esc(m.kind.toUpperCase())}</span></h3>
              <p class="panel-sub mono" dir="ltr">${esc(m.target)}</p>
            </div>
            <span class="pill ${cls}"><span class="dot"></span>${lbl}</span>
          </div>
          <div class="beat-strip">${bars}</div>
          <div class="kpi-strip">
            <div class="kpi-box"><div class="kpi-val ${m.uptime_pct >= 99 ? 'c-ok' : 'c-warn'} mono">${m.uptime_pct.toFixed(1)}%</div><div class="kpi-lbl">Uptime</div></div>
            <div class="kpi-box"><div class="kpi-val c-info mono">${m.last_ms || 0}ms</div><div class="kpi-lbl">Last Ping</div></div>
            <div class="kpi-box"><div class="kpi-val mono">${m.avg_ms || 0}ms</div><div class="kpi-lbl">Avg Latency</div></div>
          </div>
          <div class="panel-foot">
            <button type="button" class="btn btn-secondary btn-xs" data-up-probe="${esc(m.id)}">Probe Now</button>
            <button type="button" class="btn btn-danger btn-xs" data-up-del="${esc(m.id)}">Delete</button>
          </div>
        </div>`;
      }).join('') : `<div class="empty-state">No uptime monitors yet. Add an HTTP/TCP target above or click "+ Sync Hosted Sites".</div>`;
    } catch (e) { toast(e.message, 'err'); }
  }
  $('btn-up-refresh').addEventListener('click', loadUptime);
  $('up-add-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      await api('/api/uptime/add', {
        method: 'POST',
        body: JSON.stringify({
          name: $('up-name').value.trim(),
          kind: $('up-kind').value,
          target: $('up-target').value.trim(),
          interval_sec: Number($('up-interval').value || 30),
        }),
      });
      toast('Monitor added & probing…');
      $('up-name').value = '';
      $('up-target').value = '';
      setTimeout(loadUptime, 700);
    } catch (err) { toast(err.message, 'err'); }
  });
  $('btn-up-sync').addEventListener('click', async () => {
    try {
      const r = await api('/api/uptime/sync-sites', { method: 'POST' });
      toast(`Synced ${r.added} hosted site(s)`);
      setTimeout(loadUptime, 700);
    } catch (err) { toast(err.message, 'err'); }
  });
  $('uptime-list').addEventListener('click', async (e) => {
    const pr = e.target.closest('[data-up-probe]');
    if (pr) {
      pr.disabled = true;
      try {
        const r = await api('/api/uptime/probe', { method: 'POST', body: JSON.stringify({ id: pr.dataset.upProbe }) });
        toast(r.beat.ok ? `UP (${r.beat.ms}ms)` : `DOWN (${r.beat.err})`, r.beat.ok ? 'ok' : 'err');
        loadUptime();
      } catch (err) { toast(err.message, 'err'); }
      finally { pr.disabled = false; }
      return;
    }
    const dl = e.target.closest('[data-up-del]');
    if (dl) {
      try {
        await api('/api/uptime/delete', { method: 'POST', body: JSON.stringify({ id: dl.dataset.upDel }) });
        toast('Monitor removed');
        loadUptime();
      } catch (err) { toast(err.message, 'err'); }
    }
  });

  // 12. VPN Anonymity & OPSEC Hardening Suite
  async function loadAnon() {
    try {
      const d = await api('/api/opsec/anon');
      const sc = d.score ?? 0;
      $('anon-score-pill').className = `pill mono ${sc >= 80 ? 'pill-ok' : sc >= 55 ? 'pill-warn' : 'pill-err'}`;
      $('anon-score-pill').textContent = `${sc} / 100`;
      $('anon-checks').innerHTML = (d.checks || []).map((c) => {
        const cls = c.status === 'ok' ? 'pill-ok' : c.status === 'warn' ? 'pill-warn' : 'pill-err';
        return `<div class="check-row">
          <div>
            <div style="font-weight:600">${esc(c.title)}</div>
            <div class="small muted mono" dir="ltr">${esc(c.detail)}</div>
          </div>
          <span class="pill ${cls}">${esc(c.status.toUpperCase())}</span>
        </div>`;
      }).join('');

      const m = d.meta || {};
      $('anon-meta').innerHTML = `
        <div class="kv-row"><span class="muted">Primary NIC / MAC</span><span class="mono small" dir="ltr">${esc(m.primary_iface || '—')} · ${esc(m.current_mac || '—')}</span></div>
        <div class="kv-row"><span class="muted">Hostname / Timezone</span><span class="mono small" dir="ltr">${esc(m.hostname || '—')} · ${esc(m.timezone || '—')}</span></div>
        <div class="kv-row"><span class="muted">Hardening Overlay</span><span class="mono small" dir="ltr">${m.overlay_ready ? 'COMPILED (0600)' : 'Not compiled yet'}</span></div>
      `;

      const c = d.config || {};
      $('an-rot-en').checked = !!c.rotate_enabled;
      $('an-rot-min').value = c.rotate_interval_min || 30;
      $('an-doh').value = c.doh_provider || 'mullvad';
      $('an-quic').checked = c.block_quic !== false;
      $('an-stun').checked = c.block_webrtc_stun !== false;
      $('an-v4').checked = c.force_ipv4_only !== false;
      $('an-drop').checked = c.auto_alert_on_drop !== false;
      $('an-rot-info').textContent = c.last_rotated_at ? `Last: ${c.last_rotated_to} (${c.last_rotated_at})` : `Rotations: ${c.rotation_count || 0}`;
    } catch (e) { console.error(e); }
  }

  $('anon-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
      const r = await api('/api/opsec/anon/save', {
        method: 'POST',
        body: JSON.stringify({
          rotate_enabled: $('an-rot-en').checked,
          rotate_interval_min: Number($('an-rot-min').value || 30),
          doh_provider: $('an-doh').value,
          block_quic: $('an-quic').checked,
          block_webrtc_stun: $('an-stun').checked,
          force_ipv4_only: $('an-v4').checked,
          auto_alert_on_drop: $('an-drop').checked,
        }),
      });
      toast('Anonymity overlay compiled: ' + r.overlay_path);
      loadAnon();
    } catch (err) { toast(err.message, 'err'); }
  });

  $('btn-anon-rotate').addEventListener('click', async () => {
    $('btn-anon-rotate').disabled = true;
    try {
      const r = await api('/api/opsec/anon/rotate', { method: 'POST' });
      toast(`New Identity active: ${r.profile}`);
      loadAnon();
      loadOverview();
      loadIdentity(true);
    } catch (err) { toast(err.message, 'err'); }
    finally { $('btn-anon-rotate').disabled = false; }
  });

  $('btn-anon-mac').addEventListener('click', async () => {
    try {
      const r = await api('/api/opsec/anon/mac', { method: 'POST' });
      $('anon-mac-cmd').textContent = `Random MAC (${r.new_mac}) — run on server: ${r.command}`;
      $('anon-mac-cmd').classList.remove('hidden');
      toast(`Generated random unicast MAC: ${r.new_mac}`);
    } catch (err) { toast(err.message, 'err'); }
  });

  $('btn-anon-wipe').addEventListener('click', async () => {
    if (!confirm('Zero-Trace Wipe: clear all audit logs, DNS logs, site access logs & IP cache?')) return;
    try {
      const r = await api('/api/opsec/anon/wipe', { method: 'POST', body: JSON.stringify({ disconnect_vpn: false }) });
      toast(r.message || 'Wipe complete');
      loadOpsec();
      loadAnon();
    } catch (err) { toast(err.message, 'err'); }
  });

  // 13. Tor & Onion VPN Studio
  async function loadTor() {
    try {
      const [td, sd] = await Promise.all([api('/api/tor'), api('/api/sites')]);
      const st = td.status || {};
      const c = st.config || {};
      const up = !!st.running;
      $('tor-status-pill').className = `pill ${up && st.bootstrap >= 100 ? 'pill-ok' : up ? 'pill-warn' : 'pill-muted'}`;
      $('tor-status-pill').textContent = up ? `RUNNING · Bootstrap ${st.bootstrap || 0}%` : (st.installed ? 'STOPPED' : 'NOT INSTALLED');
      $('tor-ver-txt').textContent = st.version || '';

      $('tor-kpis').innerHTML = `
        <div class="kpi-box"><div class="kpi-val ${st.bootstrap >= 100 ? 'c-ok' : 'c-warn'} mono">${st.bootstrap || 0}%</div><div class="kpi-lbl">${esc(st.summary || 'Bootstrap')}</div></div>
        <div class="kpi-box"><div class="kpi-val c-info mono" dir="ltr">${esc(st.exit_ip || '—')}</div><div class="kpi-lbl">${st.is_tor ? 'Verified Tor Exit' : 'Exit IP'}</div></div>
        <div class="kpi-box"><div class="kpi-val mono">${fmtBytes(st.read_bytes || 0)}</div><div class="kpi-lbl">Tor Received</div></div>
        <div class="kpi-box"><div class="kpi-val mono">${fmtBytes(st.write_bytes || 0)}</div><div class="kpi-lbl">Tor Sent</div></div>
      `;

      $('tor-enabled').checked = !!c.enabled;
      $('tor-mode').value = c.mode || 'vpn_tor';
      if ($('tor-auto-rotate')) $('tor-auto-rotate').checked = c.auto_rotate !== false;
      if ($('tor-rotate-sec')) $('tor-rotate-sec').value = String(c.rotate_interval_sec || 300);
      if ($('tor-rotate-live')) {
        if (up && c.auto_rotate) {
          const rem = Number(st.next_rotate_in || 0);
          const mm = Math.floor(rem / 60), ss = rem % 60;
          const tStr = mm > 0 ? `${mm}m ${ss}s` : `${ss}s`;
          $('tor-rotate-live').textContent = `تعویض بعدی: ${tStr} · دفعات: ${st.rotate_count || 0}${st.last_rotated_at ? ' · آخرین: ' + st.last_rotated_at : ''}`;
        } else if (c.auto_rotate) {
          $('tor-rotate-live').textContent = `آماده (هر ${c.rotate_interval_sec || 300} ثانیه پس از روشن شدن Tor)`;
        } else {
          $('tor-rotate-live').textContent = 'تغییر خودکار IP خاموش است';
        }
      }
      $('tor-socks').value = c.socks_port || 9050;
      $('tor-dns').value = c.dns_port || 9053;
      $('tor-ctrl').value = c.control_port || 9051;
      $('tor-exits').value = c.exit_nodes || '';
      $('tor-exclude').value = c.exclude_nodes || '';
      $('tor-use-bridges').checked = !!c.use_bridges;
      $('tor-bridges').value = (c.bridges || []).join('\n');

      const sites = sd.sites || [];
      const onions = st.onion_addrs || {};
      const enabledMap = c.onion_sites || {};
      $('tor-onions-list').innerHTML = sites.length ? sites.map((s) => {
        const on = !!enabledMap[s.id];
        const addr = onions[s.id] || '';
        return `<div class="check-row">
          <div>
            <div><strong>${esc(s.name)}</strong> <span class="mono small muted" dir="ltr">${esc(s.bind_ip)}:${s.port}</span></div>
            ${addr ? `<div class="mono small c-ok" dir="ltr">http://${esc(addr)}</div>` : (on ? `<div class="small muted">Generating v3 .onion…</div>` : '')}
          </div>
          <button type="button" class="btn ${on ? 'btn-danger' : 'btn-primary'} btn-xs" data-tor-onion="${esc(s.id)}" data-enable="${!on}">${on ? 'Disable .onion' : 'Publish .onion'}</button>
        </div>`;
      }).join('') : `<div class="muted small">Create an internal website in cPanel first to publish it as a .onion Hidden Service.</div>`;

      $('tor-logs-box').textContent = (td.logs || []).join('\n') || 'Tor daemon idle.';
    } catch (e) { toast(e.message, 'err'); }
  }

  $('btn-tor-refresh').addEventListener('click', loadTor);
  $('tor-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const bridges = $('tor-bridges').value.split('\n').map((x) => x.trim()).filter(Boolean);
    try {
      await api('/api/tor/save', {
        method: 'POST',
        body: JSON.stringify({
          enabled: $('tor-enabled').checked,
          mode: $('tor-mode').value,
          auto_rotate: $('tor-auto-rotate') ? $('tor-auto-rotate').checked : true,
          rotate_interval_sec: Number(($('tor-rotate-sec') && $('tor-rotate-sec').value) || 300),
          socks_port: Number($('tor-socks').value || 9050),
          dns_port: Number($('tor-dns').value || 9053),
          control_port: Number($('tor-ctrl').value || 9051),
          exit_nodes: $('tor-exits').value.trim(),
          exclude_nodes: $('tor-exclude').value.trim(),
          use_bridges: $('tor-use-bridges').checked,
          bridges,
        }),
      });
      toast('Tor Engine updated');
      setTimeout(loadTor, 800);
    } catch (err) { toast(err.message, 'err'); }
  });
  const saveTorRotateQuick = async () => {
    try {
      const enabled = $('tor-auto-rotate').checked;
      const interval_sec = Number($('tor-rotate-sec').value || 300);
      await api('/api/tor/auto-rotate', { method: 'POST', body: JSON.stringify({ enabled, interval_sec }) });
      toast(enabled ? `تغییر خودکار IP تور روی هر ${interval_sec} ثانیه تنظیم شد` : 'تغییر خودکار IP تور خاموش شد');
      loadTor();
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  };
  if ($('tor-auto-rotate')) $('tor-auto-rotate').addEventListener('change', saveTorRotateQuick);
  if ($('tor-rotate-sec')) $('tor-rotate-sec').addEventListener('change', saveTorRotateQuick);

  $('btn-tor-newcirc').addEventListener('click', async () => {
    try {
      const r = await api('/api/tor/new-circuit', { method: 'POST' });
      toast(r.message || 'New Tor circuit requested');
      loadTor();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('btn-tor-checkip').addEventListener('click', async () => {
    $('btn-tor-checkip').disabled = true;
    try {
      const r = await api('/api/tor/check-ip', { method: 'POST' });
      toast(`Tor Exit IP: ${r.ip} (${r.is_tor ? 'Verified Tor' : 'Not Tor'})`);
      loadTor();
    } catch (err) { toast(err.message, 'err'); }
    finally { $('btn-tor-checkip').disabled = false; }
  });
  $('btn-tor-profile').addEventListener('click', async () => {
    try {
      const r = await api('/api/tor/create-profile', { method: 'POST' });
      toast(`Created sing-box profile: ${r.profile}`);
      loadOverview();
    } catch (err) { toast(err.message, 'err'); }
  });
  $('tor-onions-list').addEventListener('click', async (e) => {
    const b = e.target.closest('[data-tor-onion]');
    if (!b) return;
    b.disabled = true;
    try {
      const r = await api('/api/tor/onion/toggle', {
        method: 'POST',
        body: JSON.stringify({ site_id: b.dataset.torOnion, enable: b.dataset.enable === 'true' }),
      });
      toast(r.onion ? `Published: ${r.onion}` : 'Hidden service updated');
      loadTor();
    } catch (err) { toast(err.message, 'err'); }
    finally { b.disabled = false; }
  });

  $('btn-ins-refresh').addEventListener('click', loadInsights);
  $('ins-day').addEventListener('change', loadInsights);

  // --- MULTI-HOP VPN CHAIN -> TOR BUILDER ---
  let chainCache = [];
  let chainEligible = [];
  let chainDraftHops = [];

  async function loadChains() {
    try {
      const d = await api('/api/chains');
      chainCache = d.chains || [];
      chainEligible = d.eligible_profiles || [];
      const activeId = d.active_chain_id || '';
      const grid = $('chains-grid');
      if (!grid) return;
      if (!chainCache.length) {
        grid.innerHTML = `<div class="muted small">هنوز زنجیره‌ای ساخته نشده است. روی «⚡ ساخت خودکار» یا «+ ساخت زنجیره جدید» کلیک کنید.</div>`;
        return;
      }
      grid.innerHTML = chainCache.map((ch) => {
        const isAct = ch.id === activeId;
        const score = ch.opsec_score || 0;
        const scoreCls = score >= 85 ? 'pill-ok' : score >= 65 ? 'pill-info' : 'pill-warn';
        const lt = ch.last_test || null;
        const hopMap = {};
        if (lt && Array.isArray(lt.hops)) lt.hops.forEach((hr) => { hopMap[hr.profile] = hr; });

        const pills = (ch.hops || []).map((h, i) => {
          const hr = hopMap[h];
          const ctry = (hr && hr.country) || (ch.countries && ch.countries[i] && ch.countries[i] !== '??' ? ch.countries[i] : '');
          const pingStr = hr ? (hr.ok ? ` · ${hr.ping_ms}ms` : ' · FAIL') : '';
          const stCls = hr ? (hr.ok ? 'ok' : 'err') : '';
          return `<span class="chain-hop-pill ${stCls}">${i + 1}. ${ctry ? `[${esc(ctry)}] ` : ''}${esc(h)}${esc(pingStr)}</span>`;
        }).join('<span class="muted">→</span>');
        const torLabel = ch.tor_exit_nodes ? `🧅 Tor ${ch.tor_exit_nodes}` : '🧅 Tor';
        const torPill = ch.end_with_tor ? `<span class="muted">→</span><span class="chain-hop-pill tor">${esc(torLabel)}</span>` : '';

        let diagHTML = '';
        if (lt) {
          const exitStr = lt.exit_checked
            ? (lt.exit_ip ? `Exit: ${esc(lt.exit_ip)}${lt.exit_is_tor ? ' ✓Tor' : ''}` : `Exit Err`)
            : `Total Hops: ${lt.total_hop_ms}ms`;
          diagHTML = `<div class="chain-test-bar mono" dir="ltr">
            <span class="${lt.all_hops_ok ? 'c-ok' : 'c-err'}">${lt.all_hops_ok ? '● ALL HOPS OK' : '● HOP FAILED'} (${lt.total_hop_ms}ms)</span>
            <span class="muted">${exitStr} · ${esc(lt.tested_at)}</span>
          </div>`;
        } else if (isAct && ch.end_with_tor) {
          diagHTML = `<div class="chain-test-bar small"><span class="c-ok">✓ Access Server Ready (خروجی tor-exit از کل زنجیره رد می‌شود)</span></div>`;
        }

        const fl = Array.isArray(ch.failover_log) && ch.failover_log.length ? ch.failover_log[0] : null;
        const flHTML = fl
          ? `<div class="chain-test-bar small" style="border-color:rgba(56,189,248,0.35)"><span class="c-info">↻ جایگزینی خودکار (Hop ${fl.hop_index}): <span class="mono" dir="ltr">${esc(fl.old_hop)} → ${esc(fl.new_hop)} (${fl.new_ping_ms}ms)</span> · ${esc(fl.at)}</span></div>`
          : '';

        return `<div class="chain-card ${isAct ? 'active' : ''}">
          <div class="chain-card-head">
            <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap">
              <strong>${esc(ch.name)}</strong>
              <span class="pill ${isAct ? 'pill-ok' : 'pill-muted'}">${isAct ? 'ACTIVE' : (ch.hops || []).length + '-HOP'}</span>
              <span class="pill ${scoreCls} mono">OPSEC ${score}/100</span>
              <button type="button" class="pill ${ch.auto_failover ? 'pill-info' : 'pill-muted'}" style="cursor:pointer;border:none" data-chain-af="${esc(ch.id)}" data-af-val="${!ch.auto_failover}" title="کلیک برای روشن/خاموش کردن جایگزینی خودکار">${ch.auto_failover ? '🛡 Failover ON' : 'Failover OFF'}</button>
            </div>
            <span class="mono muted small">${esc(ch.updated_at || ch.created_at || '')}</span>
          </div>
          <div class="chain-flow-pills" dir="ltr">${pills}${torPill}</div>
          ${diagHTML}
          ${flHTML}
          <div class="row-actions" style="justify-content:flex-end;margin-top:4px;flex-wrap:wrap">
            <button type="button" class="btn btn-secondary btn-xs" data-chain-test="${esc(ch.id)}">تست مسیر</button>
            <button type="button" class="btn btn-secondary btn-xs" data-chain-heal="${esc(ch.id)}" title="بررسی و جایگزینی خودکار Hop خراب با کمترین پینگ فعال">🩺 ترمیم خودکار</button>
            <button type="button" class="btn btn-secondary btn-xs" data-chain-edit="${esc(ch.id)}">ویرایش</button>
            ${isAct && ch.end_with_tor ? `<button type="button" class="btn btn-secondary btn-xs" data-chain-rotate="1">↻ IP جدید تور</button>` : ''}
            <button type="button" class="btn btn-danger btn-xs" data-chain-del="${esc(ch.id)}">حذف</button>
            <button type="button" class="btn ${isAct ? 'btn-secondary' : 'btn-primary'} btn-xs" data-chain-act="${esc(ch.id)}">${isAct ? 'اتصال مجدد' : 'فعال‌سازی'}</button>
          </div>
        </div>`;
      }).join('');
    } catch (e) { console.error(e); }
  }

  function renderChainBuilderDraft() {
    const listEl = $('ch-hops-list');
    const prevEl = $('ch-preview');
    if (!listEl || !prevEl) return;
    if (!chainDraftHops.length) {
      listEl.innerHTML = `<div class="muted small" style="padding:10px;text-align:center">حداقل ۲ سرور VPN اضافه کنید (حداکثر ۵ سرور)</div>`;
    } else {
      listEl.innerHTML = chainDraftHops.map((h, i) => {
        const info = chainEligible.find((x) => x.name === h);
        const label = info ? `${info.country ? '[' + info.country + '] ' : ''}${info.title} (${info.kind})` : h;
        return `<div class="chain-hop-row">
          <div style="display:flex;align-items:center;gap:8px">
            <span class="pill pill-info mono">Hop ${i + 1}</span>
            <span class="mono small" dir="ltr">${esc(label)}</span>
          </div>
          <div class="row-actions">
            <button type="button" class="btn btn-secondary btn-xs" data-hop-up="${i}" ${i === 0 ? 'disabled' : ''}>↑</button>
            <button type="button" class="btn btn-secondary btn-xs" data-hop-dn="${i}" ${i === chainDraftHops.length - 1 ? 'disabled' : ''}>↓</button>
            <button type="button" class="btn btn-danger btn-xs" data-hop-rm="${i}">×</button>
          </div>
        </div>`;
      }).join('');
    }
    const endTor = $('ch-end-tor') && $('ch-end-tor').checked;
    if ($('ch-tor-exit-wrap')) $('ch-tor-exit-wrap').classList.toggle('hidden', !endTor);
    const torExit = ($('ch-tor-exit') && $('ch-tor-exit').value) || '';

    const parts = [`<span class="chain-hop-pill">You</span>`];
    const countries = new Set();
    chainDraftHops.forEach((h, i) => {
      const info = chainEligible.find((x) => x.name === h);
      if (info && info.country) countries.add(info.country);
      parts.push(`<span class="muted">──▶</span><span class="chain-hop-pill">${i + 1}. ${info && info.country ? `[${esc(info.country)}] ` : ''}${esc(h)}</span>`);
    });
    if (endTor) parts.push(`<span class="muted">──▶</span><span class="chain-hop-pill tor">🧅 Tor${torExit ? ' ' + esc(torExit) : ' (3-Hop)'}</span>`);
    parts.push(`<span class="muted">──▶</span><span class="chain-hop-pill">Internet</span>`);
    prevEl.innerHTML = parts.join('');

    // Live OPSEC Diversity Score preview
    let score = 35;
    if (chainDraftHops.length >= 2) score += 15;
    if (chainDraftHops.length >= 3) score += 10;
    if (countries.size >= 2) score += 15;
    if (countries.size >= 3) score += 5;
    if (endTor) score += 20;
    score = Math.min(100, score);
    if ($('ch-opsec-badge')) {
      $('ch-opsec-badge').className = `pill mono ${score >= 85 ? 'pill-ok' : score >= 65 ? 'pill-info' : 'pill-warn'}`;
      $('ch-opsec-badge').textContent = `OPSEC: ${score}/100`;
    }
    if ($('ch-opsec-hint')) {
      if (chainDraftHops.length < 2) {
        $('ch-opsec-hint').textContent = 'برای ساخت زنجیره حداقل ۲ سرور VPN انتخاب کنید.';
      } else if (countries.size < 2 && chainDraftHops.length >= 2) {
        $('ch-opsec-hint').textContent = '⚠ توصیه OPSEC: بهتر است Hopها از کشورهای متفاوت باشند تا ردیابی قضایی غیرممکن شود.';
      } else if (endTor) {
        $('ch-opsec-hint').textContent = `✓ عالی! ترافیک از ${chainDraftHops.length} سرور (${countries.size} کشور مجزا) + ۳ پرش Tor عبور می‌کند.`;
      } else {
        $('ch-opsec-hint').textContent = `✓ زنجیره ${chainDraftHops.length}-مرحله‌ای VPN (${countries.size} کشور). برای ناشناسی کامل، Tor را روشن نگه دارید.`;
      }
    }
  }

  async function openChainModal(editChain = null) {
    await loadChains();
    if ($('ch-edit-id')) $('ch-edit-id').value = editChain ? editChain.id : '';
    if ($('ch-modal-title')) $('ch-modal-title').textContent = editChain ? `✏️ ویرایش زنجیره: ${editChain.name}` : '🔗 سازنده زنجیره اتصال (Multi-Hop VPN → Tor)';
    chainDraftHops = editChain ? [...(editChain.hops || [])] : [];
    if ($('ch-name')) $('ch-name').value = editChain ? editChain.name : '';
    if ($('ch-end-tor')) $('ch-end-tor').checked = editChain ? !!editChain.end_with_tor : true;
    if ($('ch-auto-failover')) $('ch-auto-failover').checked = editChain ? !!editChain.auto_failover : true;
    if ($('ch-tor-exit')) $('ch-tor-exit').value = (editChain && editChain.tor_exit_nodes) ? editChain.tor_exit_nodes : '';
    const sel = $('ch-hop-select');
    if (sel) {
      sel.innerHTML = chainEligible.length
        ? chainEligible.map((p) => `<option value="${esc(p.name)}">${p.country ? `[${esc(p.country)}] ` : ''}${esc(p.title)} · ${esc(p.kind)} (${esc(p.name)})</option>`).join('')
        : `<option value="">هیچ پروفایل VPN واجد شرایطی یافت نشد</option>`;
    }
    renderChainBuilderDraft();
    $('chain-modal').classList.remove('hidden');
    if ($('ch-name')) $('ch-name').focus();
  }

  if ($('btn-chain-open')) $('btn-chain-open').addEventListener('click', () => openChainModal(null));
  if ($('btn-chain-open-dash')) $('btn-chain-open-dash').addEventListener('click', () => openChainModal(null));
  if ($('btn-chain-auto')) {
    $('btn-chain-auto').addEventListener('click', async () => {
      const btn = $('btn-chain-auto');
      btn.disabled = true;
      btn.textContent = 'در حال تست پینگ و انتخاب بهترین کشورها…';
      try {
        const r = await api('/api/chains/auto', {
          method: 'POST',
          body: JSON.stringify({ hops: 3, end_with_tor: true }),
        });
        toast(`زنجیره خودکار «${r.chain.name}» با امتیاز OPSEC ${r.chain.opsec_score}/100 ساخته شد`);
        loadChains();
        loadProfiles();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
      finally {
        btn.disabled = false;
        btn.textContent = '⚡ ساخت خودکار (3-Hop + Tor)';
      }
    });
  }
  if ($('ch-hop-add')) {
    $('ch-hop-add').addEventListener('click', () => {
      const val = $('ch-hop-select').value;
      if (!val) return;
      if (chainDraftHops.length >= 5) { toast('حداکثر ۵ پرش (Hop) مجاز است', 'err'); return; }
      if (chainDraftHops.includes(val)) { toast('این سرور قبلاً در زنجیره اضافه شده است', 'err'); return; }
      chainDraftHops.push(val);
      renderChainBuilderDraft();
    });
  }
  if ($('ch-end-tor')) $('ch-end-tor').addEventListener('change', renderChainBuilderDraft);
  if ($('ch-tor-exit')) $('ch-tor-exit').addEventListener('change', renderChainBuilderDraft);
  if ($('ch-hops-list')) {
    $('ch-hops-list').addEventListener('click', (e) => {
      const up = e.target.closest('[data-hop-up]');
      const dn = e.target.closest('[data-hop-dn]');
      const rm = e.target.closest('[data-hop-rm]');
      if (up) {
        const i = Number(up.dataset.hopUp);
        if (i > 0) [chainDraftHops[i - 1], chainDraftHops[i]] = [chainDraftHops[i], chainDraftHops[i - 1]];
        renderChainBuilderDraft();
      } else if (dn) {
        const i = Number(dn.dataset.hopDn);
        if (i < chainDraftHops.length - 1) [chainDraftHops[i + 1], chainDraftHops[i]] = [chainDraftHops[i], chainDraftHops[i + 1]];
        renderChainBuilderDraft();
      } else if (rm) {
        chainDraftHops.splice(Number(rm.dataset.hopRm), 1);
        renderChainBuilderDraft();
      }
    });
  }
  if ($('chain-form')) {
    $('chain-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      if (chainDraftHops.length < 2) { toast('حداقل ۲ سرور VPN برای ساخت زنجیره لازم است', 'err'); return; }
      const btn = $('ch-submit-btn');
      btn.disabled = true;
      try {
        const r = await api('/api/chains/save', {
          method: 'POST',
          body: JSON.stringify({
            id: ($('ch-edit-id') && $('ch-edit-id').value) || '',
            name: $('ch-name').value.trim(),
            hops: chainDraftHops,
            end_with_tor: $('ch-end-tor').checked,
            auto_failover: $('ch-auto-failover') ? $('ch-auto-failover').checked : true,
            tor_exit_nodes: ($('ch-tor-exit') && $('ch-tor-exit').value) || '',
          }),
        });
        toast(`زنجیره «${r.chain.name}» با موفقیت ذخیره و اعتبارسنجی شد`);
        $('chain-modal').classList.add('hidden');
        loadChains();
        loadProfiles();
        loadOverview();
      } catch (err) { toast(err.message, 'err'); }
      finally { btn.disabled = false; }
    });
  }
  if ($('toggle-auto-ping')) {
    $('toggle-auto-ping').addEventListener('change', async (e) => {
      try {
        await api('/api/profiles/auto-ping', { method: 'POST', body: JSON.stringify({ enabled: e.target.checked }) });
        toast(e.target.checked ? 'پینگ خودکار سرورها فعال شد' : 'پینگ خودکار سرورها خاموش شد');
        setTimeout(loadProfiles, 600);
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('chains-grid')) {
    $('chains-grid').addEventListener('click', async (e) => {
      const act = e.target.closest('[data-chain-act]');
      const del = e.target.closest('[data-chain-del]');
      const tst = e.target.closest('[data-chain-test]');
      const edt = e.target.closest('[data-chain-edit]');
      const rot = e.target.closest('[data-chain-rotate]');
      const heal = e.target.closest('[data-chain-heal]');
      const af = e.target.closest('[data-chain-af]');
      if (af) {
        try {
          const en = af.dataset.afVal === 'true';
          await api('/api/chains/toggle-failover', { method: 'POST', body: JSON.stringify({ id: af.dataset.chainAf, enabled: en }) });
          toast(en ? 'جایگزینی خودکار (Auto-Failover) روشن شد' : 'جایگزینی خودکار خاموش شد');
          loadChains();
        } catch (err) { toast(err.message, 'err'); }
      } else if (heal) {
        heal.disabled = true;
        heal.textContent = 'در حال بررسی و جایگزینی…';
        try {
          const r = await api('/api/chains/heal', { method: 'POST', body: JSON.stringify({ id: heal.dataset.chainHeal }) });
          if (r.healed && Array.isArray(r.events) && r.events.length) {
            const ev = r.events[0];
            toast(`Hop خراب (${ev.old_hop}) با کمترین پینگ (${ev.new_hop} · ${ev.new_ping_ms}ms) جایگزین شد`);
          } else {
            toast('همه Hopهای این زنجیره سالم هستند — نیازی به جایگزینی نبود');
          }
          loadChains();
          loadOverview();
        } catch (err) { toast(err.message, 'err'); }
        finally { heal.disabled = false; heal.textContent = '🩺 ترمیم خودکار'; }
      } else if (act) {
        act.disabled = true;
        try {
          const r = await api('/api/chains/activate', { method: 'POST', body: JSON.stringify({ id: act.dataset.chainAct }) });
          toast(r.message || 'زنجیره فعال شد');
          loadChains();
          loadProfiles();
          loadOverview();
        } catch (err) { toast(err.message, 'err'); }
        finally { act.disabled = false; }
      } else if (tst) {
        tst.disabled = true;
        tst.textContent = 'در حال تست…';
        try {
          const r = await api('/api/chains/test', { method: 'POST', body: JSON.stringify({ id: tst.dataset.chainTest }) });
          const res = r.result || {};
          const msg = res.all_hops_ok
            ? `همه Hopها سالم (${res.total_hop_ms}ms)${res.exit_ip ? ' · Exit: ' + res.exit_ip : ''}`
            : 'برخی Hopها در دسترس نیستند!';
          toast(msg, res.all_hops_ok ? 'ok' : 'err');
          loadChains();
        } catch (err) { toast(err.message, 'err'); }
        finally { tst.disabled = false; tst.textContent = 'تست مسیر'; }
      } else if (edt) {
        const ch = chainCache.find((x) => x.id === edt.dataset.chainEdit);
        if (ch) openChainModal(ch);
      } else if (rot) {
        rot.disabled = true;
        rot.textContent = 'در حال تعویض IP…';
        try {
          const r = await api('/api/chains/rotate', { method: 'POST' });
          toast(r.ip ? `IP جدید تور: ${r.ip}` : 'مدار جدید Tor درخواست شد');
          loadOverview();
        } catch (err) { toast(err.message, 'err'); }
        finally { rot.disabled = false; rot.textContent = '↻ IP جدید تور'; }
      } else if (del) {
        if (!confirm('این زنجیره حذف شود؟')) return;
        try {
          await api('/api/chains/delete', { method: 'POST', body: JSON.stringify({ id: del.dataset.chainDel }) });
          toast('زنجیره حذف شد');
          loadChains();
          loadProfiles();
          loadOverview();
        } catch (err) { toast(err.message, 'err'); }
      }
    });
  }

  // --- 1. MULTI-NODE FLEET CONTROL ---
  async function loadFleet() {
    try {
      const d = await api('/api/fleet');
      const nodes = d.nodes || [];
      const g = $('fleet-grid');
      if (!g) return;
      if (!nodes.length) {
        g.innerHTML = `<div class="muted small">هنوز سرور ریموتی اضافه نشده است. از فرم بالا اولین سرور LINKA را متصل کنید.</div>`;
        return;
      }
      g.innerHTML = nodes.map((n) => `
        <div class="panel">
          <div class="panel-head">
            <div>
              <h3 class="panel-title">${n.country ? `<span class="tag mono">${esc(n.country)}</span> ` : ''}${esc(n.name)} <span class="pill pill-muted">${esc(n.role.toUpperCase())}</span></h3>
              <p class="panel-sub mono" dir="ltr">${esc(n.url)}</p>
            </div>
            <span class="pill ${n.online ? 'pill-ok' : 'pill-err'}">${n.online ? `ONLINE · ${n.latency_ms}ms` : 'OFFLINE'}</span>
          </div>
          <div class="kv-list">
            <div class="kv-row"><span class="muted">Version / State</span><span class="mono" dir="ltr">${esc(n.version || '—')} · ${esc(n.state || '—')}</span></div>
            <div class="kv-row"><span class="muted">Exit Mode</span><span class="mono c-info" dir="ltr">${esc(n.exit_mode || '—')}</span></div>
            <div class="kv-row"><span class="muted">Tor Exit IP</span><span class="mono" dir="ltr">${esc(n.tor_exit_ip || '—')}</span></div>
            <div class="kv-row"><span class="muted">Access Users</span><span class="mono">${n.online_users || 0} / ${n.total_users || 0} online</span></div>
            ${n.last_err ? `<div class="kv-row"><span class="muted">Error</span><span class="c-err small">${esc(n.last_err)}</span></div>` : ''}
          </div>
          <div class="panel-foot" style="flex-wrap:wrap;gap:6px">
            <div class="row-actions">
              <button class="btn btn-secondary btn-xs" data-fl-act="probe" data-fl-id="${esc(n.id)}">↻ Ping</button>
              <button class="btn btn-primary btn-xs" data-fl-act="rotate_tor" data-fl-id="${esc(n.id)}">🧅 IP جدید تور</button>
              <button class="btn btn-danger btn-xs" data-fl-act="panic" data-fl-id="${esc(n.id)}">🛑 Panic</button>
            </div>
            <button class="btn btn-danger btn-xs" data-fl-del="${esc(n.id)}">حذف</button>
          </div>
        </div>`).join('');
    } catch (e) { toast(e.message, 'err'); }
  }
  if ($('fleet-add-form')) {
    $('fleet-add-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/fleet/add', {
          method: 'POST',
          body: JSON.stringify({
            name: $('fl-name').value.trim(),
            url: $('fl-url').value.trim(),
            api_key: $('fl-key').value.trim(),
            role: $('fl-role').value,
            country: $('fl-country').value.trim(),
          }),
        });
        toast('سرور به ناوگان اضافه شد');
        $('fleet-add-form').reset();
        loadFleet();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-fleet-probe')) {
    $('btn-fleet-probe').addEventListener('click', async () => {
      try {
        await api('/api/fleet/probe', { method: 'POST', body: JSON.stringify({}) });
        toast('وضعیت همه سرورها بروزرسانی شد');
        loadFleet();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('fleet-grid')) {
    $('fleet-grid').addEventListener('click', async (e) => {
      const act = e.target.closest('[data-fl-act]');
      const del = e.target.closest('[data-fl-del]');
      if (act) {
        if (act.dataset.flAct === 'panic' && !confirm('قطع اضطراری روی سرور ریموت اجرا شود؟')) return;
        try {
          await api('/api/fleet/action', { method: 'POST', body: JSON.stringify({ id: act.dataset.flId, action: act.dataset.flAct }) });
          toast(`عملیات ${act.dataset.flAct} روی سرور ریموت انجام شد`);
          loadFleet();
        } catch (err) { toast(err.message, 'err'); }
      } else if (del) {
        if (!confirm('سرور از ناوگان حذف شود؟')) return;
        try {
          await api('/api/fleet/delete', { method: 'POST', body: JSON.stringify({ id: del.dataset.flDel }) });
          toast('سرور حذف شد');
          loadFleet();
        } catch (err) { toast(err.message, 'err'); }
      }
    });
  }

  // --- 2. DECOY TRAFFIC OBFUSCATION ---
  async function loadDecoy() {
    try {
      const d = await api('/api/opsec/decoy');
      const c = d.config || {};
      if ($('decoy-pill')) {
        $('decoy-pill').className = `pill ${d.running ? 'pill-ok' : 'pill-muted'}`;
        $('decoy-pill').textContent = d.running ? 'ACTIVE' : 'OFF';
      }
      if ($('dc-enabled')) $('dc-enabled').checked = !!c.enabled;
      if ($('dc-intensity')) $('dc-intensity').value = c.intensity || 'medium';
      if ($('dc-route')) $('dc-route').value = c.route_via || 'auto';
      if ($('decoy-stats')) {
        $('decoy-stats').innerHTML = `
          <div class="kv-row"><span class="muted">Bursts Sent</span><span class="mono c-info">${d.bursts_sent || 0}</span></div>
          <div class="kv-row"><span class="muted">Decoy Traffic</span><span class="mono">${fmtBytes(d.bytes_generated || 0)}</span></div>
          <div class="kv-row"><span class="muted">Last Route / Time</span><span class="mono small" dir="ltr">${esc(d.last_route || '—')} · ${esc(d.last_burst_at || '—')}</span></div>
          ${d.last_err ? `<div class="kv-row"><span class="muted">Status</span><span class="c-warn small">${esc(d.last_err)}</span></div>` : ''}
        `;
      }
    } catch (_) {}
  }
  if ($('decoy-form')) {
    $('decoy-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/opsec/decoy/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('dc-enabled').checked,
            intensity: $('dc-intensity').value,
            route_via: $('dc-route').value,
          }),
        });
        toast('تنظیمات ترافیک جعلی ذخیره شد');
        loadDecoy();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-decoy-burst')) {
    $('btn-decoy-burst').addEventListener('click', async () => {
      try {
        const r = await api('/api/opsec/decoy/burst', { method: 'POST', body: JSON.stringify({}) });
        toast(`ترافیک جعلی (${fmtBytes(r.bytes)}) از مسیر ${r.route} ارسال شد`);
        loadDecoy();
      } catch (err) { toast(err.message, 'err'); }
    });
  }

  // --- 3. ENCRYPTED VAULT & DURESS PASSWORD ---
  async function loadVault() {
    try {
      const d = await api('/api/opsec/vault');
      const v = d.vault || {};
      if ($('duress-pill')) {
        $('duress-pill').className = `pill ${d.duress_enabled ? 'pill-warn' : 'pill-muted'}`;
        $('duress-pill').textContent = d.duress_enabled ? 'Duress ARMED' : 'Duress OFF';
      }
      if ($('vault-info')) {
        $('vault-info').innerHTML = `
          <div class="kv-row"><span class="muted">Cipher</span><span class="mono small" dir="ltr">${esc(v.cipher || 'AES-256-GCM')}</span></div>
          <div class="kv-row"><span class="muted">Vault Status</span><span class="mono">${v.exists ? `Sealed (${v.file_count} files · ${fmtBytes(v.size_bytes)})` : 'Not Sealed Yet'}</span></div>
          ${v.sealed_at ? `<div class="kv-row"><span class="muted">Sealed At</span><span class="mono small" dir="ltr">${esc(v.sealed_at)}</span></div>` : ''}
        `;
      }
    } catch (_) {}
  }
  if ($('btn-vt-seal')) {
    $('btn-vt-seal').addEventListener('click', async () => {
      try {
        const r = await api('/api/opsec/vault/seal', { method: 'POST', body: JSON.stringify({ passphrase: $('vt-pass').value }) });
        toast(`گاوصندوق با AES-256-GCM رمزنگاری شد (${r.vault.file_count} فایل)`);
        $('vt-pass').value = '';
        loadVault();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-vt-restore')) {
    $('btn-vt-restore').addEventListener('click', async () => {
      if (!confirm('فایل‌های پیکربندی از گاوصندوق رمزگشایی و جایگزین شوند؟')) return;
      try {
        const r = await api('/api/opsec/vault/restore', { method: 'POST', body: JSON.stringify({ passphrase: $('vt-pass').value }) });
        toast(`${r.restored} فایل با موفقیت رمزگشایی و بازیابی شد`);
        $('vt-pass').value = '';
        loadVault();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-dr-set')) {
    $('btn-dr-set').addEventListener('click', async () => {
      try {
        await api('/api/opsec/duress/set', {
          method: 'POST',
          body: JSON.stringify({ current_password: $('dr-cur').value, duress_password: $('dr-new').value }),
        });
        toast('رمز اضطراری (Duress) با موفقیت تنظیم شد');
        $('dr-cur').value = '';
        $('dr-new').value = '';
        loadVault();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-dr-clear')) {
    $('btn-dr-clear').addEventListener('click', async () => {
      try {
        await api('/api/opsec/duress/clear', { method: 'POST', body: JSON.stringify({}) });
        toast('رمز اضطراری حذف شد');
        loadVault();
      } catch (err) { toast(err.message, 'err'); }
    });
  }

  // --- 4. VLESS + XTLS-REALITY ANTI-DPI SERVER ---
  async function loadReality() {
    try {
      const d = await api('/api/reality');
      const st = d.status || {};
      if ($('rl-status-pill')) {
        $('rl-status-pill').className = `pill ${st.running ? 'pill-ok' : 'pill-muted'}`;
        $('rl-status-pill').textContent = st.running ? `RUNNING :${st.listen_port}` : 'STOPPED';
      }
      if ($('rl-enabled')) $('rl-enabled').checked = !!st.enabled;
      if ($('rl-exit')) $('rl-exit').value = st.exit_mode || 'active_chain_tor';
      if ($('rl-host')) $('rl-host').value = st.server_host || '';
      if ($('rl-port')) $('rl-port').value = st.listen_port || 8443;
      if ($('rl-sni')) $('rl-sni').value = st.sni || 'www.microsoft.com';
      if ($('rl-key-info')) $('rl-key-info').textContent = `PBK: ${(st.public_key || '—').slice(0, 18)}… · SID: ${st.short_id || '—'}${st.last_err ? ' · ERR: ' + st.last_err : ''}`;
      const list = st.clients || [];
      if ($('rl-clients-list')) {
        $('rl-clients-list').innerHTML = list.length ? list.map((c) => `
          <div class="check-row">
            <div>
              <strong>${esc(c.name)}</strong>
              <span class="mono small muted" dir="ltr" style="margin-inline-start:8px">${esc(c.uuid)}</span>
            </div>
            <div class="row-actions">
              <button type="button" class="btn btn-primary btn-xs" data-rl-exp="${esc(c.id)}" data-rl-name="${esc(c.name)}">Export vless:// &amp; QR</button>
              <button type="button" class="btn btn-danger btn-xs" data-rl-del="${esc(c.id)}">×</button>
            </div>
          </div>`).join('') : `<div class="muted small">هنوز کلاینت Reality ساخته نشده است.</div>`;
      }
    } catch (_) {}
  }
  if ($('reality-form')) {
    $('reality-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/reality/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('rl-enabled').checked,
            listen_port: Number($('rl-port').value || 8443),
            server_host: $('rl-host').value.trim(),
            sni: $('rl-sni').value,
            exit_mode: $('rl-exit').value,
          }),
        });
        toast('سرور VLESS + XTLS-Reality بروزرسانی شد');
        loadReality();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-rl-regen')) {
    $('btn-rl-regen').addEventListener('click', async () => {
      if (!confirm('کلیدهای X25519 و Short ID مجدداً تولید شوند؟ (کلاینت‌های قبلی نیاز به لینک جدید خواهند داشت)')) return;
      try {
        await api('/api/reality/regen-keys', { method: 'POST', body: JSON.stringify({}) });
        toast('کلیدهای X25519 جدید تولید شدند');
        loadReality();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-rl-cli-add')) {
    $('btn-rl-cli-add').addEventListener('click', async () => {
      const name = $('rl-cli-name').value.trim();
      if (!name) return;
      try {
        await api('/api/reality/client/add', { method: 'POST', body: JSON.stringify({ name }) });
        $('rl-cli-name').value = '';
        toast(`کلاینت Reality «${name}» ساخته شد`);
        loadReality();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('rl-clients-list')) {
    $('rl-clients-list').addEventListener('click', async (e) => {
      const exp = e.target.closest('[data-rl-exp]');
      const del = e.target.closest('[data-rl-del]');
      if (exp) {
        try {
          const r = await api('/api/reality/client/export', {
            method: 'POST',
            body: JSON.stringify({ id: exp.dataset.rlExp, host: $('rl-host').value.trim() }),
          });
          $('exp-title').textContent = `VLESS + Reality: ${exp.dataset.rlName}`;
          $('exp-conf').value = r.uri || '';
          if (r.qr_svg) {
            $('exp-qr').innerHTML = r.qr_svg;
            $('exp-qr').classList.remove('hidden');
          } else {
            $('exp-qr').classList.add('hidden');
          }
          $('export-modal').classList.remove('hidden');
        } catch (err) { toast(err.message, 'err'); }
      } else if (del) {
        try {
          await api('/api/reality/client/delete', { method: 'POST', body: JSON.stringify({ id: del.dataset.rlDel }) });
          toast('کلاینت Reality حذف شد');
          loadReality();
        } catch (err) { toast(err.message, 'err'); }
      }
    });
  }

  // --- 5. SELF-HEALING ANTI-DPI ENGINE ---
  async function loadAntiDPI() {
    try {
      const d = await api('/api/opsec/antidpi');
      const c = d.config || {};
      if ($('adpi-pill')) {
        const cls = d.health_state === 'healthy' ? 'pill-ok' : d.health_state === 'healing' ? 'pill-err' : 'pill-warn';
        $('adpi-pill').className = `pill ${cls}`;
        $('adpi-pill').textContent = `${(d.health_state || 'healthy').toUpperCase()}${d.proxy_ms > 0 ? ' · ' + d.proxy_ms + 'ms' : ''}`;
      }
      if ($('adpi-en')) $('adpi-en').checked = !!c.enabled;
      if ($('adpi-heal')) $('adpi-heal').checked = !!c.auto_heal_chain;
      if ($('adpi-port')) $('adpi-port').checked = !!c.auto_rotate_port;
      if ($('adpi-iv')) $('adpi-iv').value = c.check_interval_sec || 45;
      if ($('adpi-ms')) $('adpi-ms').value = c.latency_spike_ms || 1800;
      const evs = d.events || [];
      if ($('adpi-events')) {
        $('adpi-events').innerHTML = evs.length ? evs.map((e) => `
          <div class="check-row"><span class="small"><strong class="mono">${esc(e.at)}</strong> [${esc(e.kind)}] ${esc(e.detail)}</span><span class="pill pill-info small">${esc(e.action_taken || 'ok')}</span></div>`).join('')
          : `<div class="muted small">هیچ اختلال DPI ثبت نشده است (آخرین بررسی: ${esc(d.last_check_at || '—')})</div>`;
      }
    } catch (_) {}
  }
  if ($('adpi-form')) {
    $('adpi-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/opsec/antidpi/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('adpi-en').checked,
            auto_heal_chain: $('adpi-heal').checked,
            auto_rotate_port: $('adpi-port').checked,
            auto_tor_fallback: true,
            check_interval_sec: Number($('adpi-iv').value || 45),
            latency_spike_ms: Number($('adpi-ms').value || 1800),
          }),
        });
        toast('تنظیمات Anti-DPI ذخیره شد');
        loadAntiDPI();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-adpi-probe')) {
    $('btn-adpi-probe').addEventListener('click', async () => {
      try {
        await api('/api/opsec/antidpi/probe', { method: 'POST', body: JSON.stringify({}) });
        toast('بررسی Anti-DPI انجام شد');
        loadAntiDPI();
      } catch (err) { toast(err.message, 'err'); }
    });
  }

  // --- 6. TELEGRAM OPS & USER BOT ---
  async function loadTGBot() {
    try {
      const d = await api('/api/tgbot');
      if ($('tg-bot-pill')) {
        $('tg-bot-pill').className = `pill ${d.enabled && d.has_token ? 'pill-ok' : 'pill-muted'}`;
        $('tg-bot-pill').textContent = d.enabled && d.has_token ? (d.bot_username ? '@' + d.bot_username : 'RUNNING') : 'OFF';
      }
      if ($('tgb-en')) $('tgb-en').checked = !!d.enabled;
      if ($('tgb-admins')) $('tgb-admins').value = (d.admin_chat_ids || []).join(', ');
      if ($('tgb-url')) $('tgb-url').value = d.public_panel_url || location.origin;
      if ($('tgb-portal')) $('tgb-portal').checked = d.allow_user_portal !== false;
    } catch (_) {}
  }
  if ($('tgbot-form')) {
    $('tgbot-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/tgbot/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('tgb-en').checked,
            bot_token: $('tgb-tok').value.trim(),
            admin_chat_ids: $('tgb-admins').value.trim(),
            public_panel_url: $('tgb-url').value.trim(),
            allow_user_portal: $('tgb-portal').checked,
          }),
        });
        $('tgb-tok').value = '';
        toast('تنظیمات ربات تلگرام ذخیره شد');
        loadTGBot();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-tgb-test')) {
    $('btn-tgb-test').addEventListener('click', async () => {
      try {
        const r = await api('/api/tgbot/test', { method: 'POST', body: JSON.stringify({}) });
        toast(`ربات متصل است: @${r.username}`);
        loadTGBot();
      } catch (err) { toast(err.message, 'err'); }
    });
  }

  // --- 7. ACCOUNTING, QUOTA/EXPIRY PLANS & USER PORTAL ---
  async function loadPlans() {
    try {
      const d = await api('/api/plans');
      const list = d.plans || [];
      const tb = $('plans-tbody');
      if (!tb) return;
      if (!list.length) {
        tb.innerHTML = `<tr><td colspan="7" class="muted" style="text-align:center;padding:18px">هنوز کاربری در Access Server ساخته نشده است.</td></tr>`;
        return;
      }
      tb.innerHTML = list.map((p) => {
        const portalURL = `${location.origin}/u/${p.token}`;
        return `<tr data-plan-row="${p.server_id}:${p.client_id}">
          <td><strong>${esc(p.client_name)}</strong><div class="mono small muted">${esc(p.server_name)} · ${esc(p.ip)}</div></td>
          <td><span class="pill ${p.status === 'ONLINE' ? 'pill-ok' : (p.expired || p.exceeded) ? 'pill-err' : 'pill-muted'}">${esc(p.status)}</span></td>
          <td class="mono" dir="ltr">${(p.used_gb || 0).toFixed(2)} GB</td>
          <td><input type="number" step="0.5" min="0" class="input input-xs mono pl-quota" dir="ltr" value="${p.quota_gb || 0}" style="width:78px" title="0 = نامحدود" /></td>
          <td><input type="date" class="input input-xs mono pl-exp" dir="ltr" value="${esc(p.expires_at || '')}" style="width:132px" /></td>
          <td>
            <div class="row-actions">
              <a href="${esc(portalURL)}" target="_blank" rel="noopener" class="btn btn-secondary btn-xs">باز کردن</a>
              <button type="button" class="btn btn-secondary btn-xs" data-pl-copy="${esc(portalURL)}">کپی لینک</button>
            </div>
          </td>
          <td class="col-actions"><button type="button" class="btn btn-primary btn-xs" data-pl-save="${p.server_id}:${p.client_id}">ذخیره</button></td>
        </tr>`;
      }).join('');
    } catch (_) {}
  }
  if ($('btn-plans-refresh')) $('btn-plans-refresh').addEventListener('click', loadPlans);
  if ($('plans-tbody')) {
    $('plans-tbody').addEventListener('click', async (e) => {
      const cp = e.target.closest('[data-pl-copy]');
      const sv = e.target.closest('[data-pl-save]');
      if (cp) {
        try { await navigator.clipboard.writeText(cp.dataset.plCopy); toast('لینک پورتال کپی شد'); } catch (_) { toast(cp.dataset.plCopy); }
      } else if (sv) {
        const [sid, cid] = sv.dataset.plSave.split(':').map(Number);
        const tr = sv.closest('tr');
        try {
          await api('/api/plans/save', {
            method: 'POST',
            body: JSON.stringify({
              server_id: sid,
              client_id: cid,
              quota_gb: Number(tr.querySelector('.pl-quota').value || 0),
              expires_at: tr.querySelector('.pl-exp').value,
              auto_disable: true,
            }),
          });
          toast('پلن کاربر ذخیره شد');
          loadPlans();
        } catch (err) { toast(err.message, 'err'); }
      }
    });
  }

  // --- 8. IDS / IPS & THREAT INTELLIGENCE ---
  async function loadIDS() {
    try {
      const d = await api('/api/ids');
      const c = d.config || {};
      if ($('ids-feed-pill')) $('ids-feed-pill').textContent = `Threat Feed: ${d.threat_feed_count || 0} IPs`;
      if ($('ids-en')) $('ids-en').checked = !!c.enabled;
      if ($('ids-autoban')) $('ids-autoban').checked = !!c.auto_ban;
      if ($('ids-ssh')) $('ids-ssh').value = c.ssh_threshold || 6;
      if ($('ids-web')) $('ids-web').value = c.web_threshold || 8;
      const evs = d.events || [];
      if ($('ids-events-list')) {
        $('ids-events-list').innerHTML = evs.length ? evs.map((e) => `
          <div class="check-row"><span class="small"><strong class="mono">${esc(e.at)}</strong> [${esc(e.source)}] <span class="mono c-err" dir="ltr">${esc(e.ip)}</span> — ${esc(e.reason)}</span><span class="pill ${e.banned ? 'pill-err' : 'pill-warn'}">${e.banned ? 'BANNED' : 'DETECTED'}</span></div>`).join('')
          : `<div class="muted small">هیچ حمله Brute-Force شناسایی نشده است (آخرین اسکن: ${esc(d.last_scan_at || '—')})</div>`;
      }
    } catch (_) {}
  }
  if ($('ids-form')) {
    $('ids-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/ids/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('ids-en').checked,
            auto_ban: $('ids-autoban').checked,
            ssh_threshold: Number($('ids-ssh').value || 6),
            web_threshold: Number($('ids-web').value || 8),
          }),
        });
        toast('تنظیمات IDS ذخیره شد');
        loadIDS();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-ids-scan')) {
    $('btn-ids-scan').addEventListener('click', async () => {
      try {
        await api('/api/ids/scan', { method: 'POST', body: JSON.stringify({}) });
        toast('اسکن لاگ‌های امنیتی انجام شد');
        loadIDS();
        loadFirewall();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-ids-feed')) {
    $('btn-ids-feed').addEventListener('click', async () => {
      try {
        const r = await api('/api/ids/sync-feed', { method: 'POST', body: JSON.stringify({}) });
        toast(`${r.count} IP مخرب جهانی همگام‌سازی و مسدود شد`);
        loadIDS();
      } catch (err) { toast(err.message, 'err'); }
    });
  }

  // --- 9. ENCRYPTED AUTO-BACKUP & DISASTER RECOVERY ---
  async function loadBackups() {
    try {
      const d = await api('/api/backups');
      if ($('bk-en')) $('bk-en').checked = !!d.enabled;
      if ($('bk-hrs')) $('bk-hrs').value = d.schedule_hours || 24;
      if ($('bk-keep')) $('bk-keep').value = d.keep_local || 5;
      if ($('bk-tg')) $('bk-tg').checked = !!d.send_telegram;
      const recs = d.records || [];
      if ($('bk-records-list')) {
        $('bk-records-list').innerHTML = recs.length ? recs.map((r) => `
          <div class="check-row">
            <div><strong class="mono small" dir="ltr">${esc(r.filename)}</strong><div class="small muted">${esc(r.at)} · ${r.file_count} files · ${fmtBytes(r.size_bytes)}${r.telegram_sent ? ' · ✈ Telegram' : ''}</div></div>
            <div class="row-actions">
              <a href="/api/backups/download?id=${esc(r.id)}" class="btn btn-secondary btn-xs">دانلود</a>
              <button type="button" class="btn btn-danger btn-xs" data-bk-rest="${esc(r.id)}">بازیابی</button>
            </div>
          </div>`).join('') : `<div class="muted small">هنوز بکاپ رمزنگاری‌شده‌ای گرفته نشده است.</div>`;
      }
    } catch (_) {}
  }
  if ($('backup-form')) {
    $('backup-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/backups/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('bk-en').checked,
            schedule_hours: Number($('bk-hrs').value || 24),
            keep_local: Number($('bk-keep').value || 5),
            passphrase: $('bk-pass').value,
            send_telegram: $('bk-tg').checked,
          }),
        });
        $('bk-pass').value = '';
        toast('تنظیمات بکاپ خودکار ذخیره شد');
        loadBackups();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-bk-run')) {
    $('btn-bk-run').addEventListener('click', async () => {
      try {
        const r = await api('/api/backups/run', { method: 'POST', body: JSON.stringify({ passphrase: $('bk-pass').value }) });
        toast(`بکاپ رمزنگاری‌شده ساخته شد: ${r.record.filename}`);
        loadBackups();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('bk-records-list')) {
    $('bk-records-list').addEventListener('click', async (e) => {
      const b = e.target.closest('[data-bk-rest]');
      if (!b) return;
      if (!confirm('این بکاپ رمزگشایی و روی سرور بازیابی شود؟')) return;
      try {
        const r = await api('/api/backups/restore', { method: 'POST', body: JSON.stringify({ id: b.dataset.bkRest, passphrase: $('bk-pass').value }) });
        toast(`${r.restored} فایل با موفقیت بازیابی شد`);
      } catch (err) { toast(err.message, 'err'); }
    });
  }

  // --- LIVE CONNECTIONS INSPECTOR ---
  let liveConnsCache = [];
  async function loadLiveConnections() {
    try {
      const d = await api('/api/connections');
      liveConnsCache = d.connections || [];
      if ($('conn-count-pill')) $('conn-count-pill').textContent = `${liveConnsCache.length} active`;
      renderLiveConnections();
    } catch (_) {}
  }
  function renderLiveConnections() {
    const tb = $('conns-tbody');
    if (!tb) return;
    const q = (($('conn-search') && $('conn-search').value) || '').toLowerCase().trim();
    const list = q ? liveConnsCache.filter((c) => `${c.host} ${c.dst_ip} ${c.dst_port} ${(c.chains || []).join(' ')}`.toLowerCase().includes(q)) : liveConnsCache;
    if (!list.length) {
      tb.innerHTML = `<tr><td colspan="5" class="muted" style="text-align:center;padding:18px">اتصال فعالی در sing-box یافت نشد.</td></tr>`;
      return;
    }
    tb.innerHTML = list.slice(0, 80).map((c) => `
      <tr>
        <td class="mono small" dir="ltr"><strong>${esc(c.host || c.dst_ip)}</strong>:${esc(c.dst_port)}<div class="muted">${esc(c.dst_ip)}</div></td>
        <td><span class="tag mono">${esc(c.network)}</span></td>
        <td class="mono small muted" dir="ltr">${esc((c.chains || []).join(' ← '))}</td>
        <td class="mono small" dir="ltr"><span class="c-info">↓ ${fmtBytes(c.download)}</span> · <span class="c-sec">↑ ${fmtBytes(c.upload)}</span></td>
        <td class="col-actions">
          <div class="row-actions">
            ${c.host && c.host !== c.dst_ip ? `<button type="button" class="btn btn-secondary btn-xs" data-conn-blk="${esc(c.host)}" data-conn-id="${esc(c.id)}">Block</button>` : ''}
            <button type="button" class="btn btn-danger btn-xs" data-conn-kill="${esc(c.id)}">Kill</button>
          </div>
        </td>
      </tr>`).join('');
  }
  if ($('conn-search')) $('conn-search').addEventListener('input', renderLiveConnections);
  if ($('btn-conn-refresh')) $('btn-conn-refresh').addEventListener('click', loadLiveConnections);
  if ($('btn-conn-killall')) {
    $('btn-conn-killall').addEventListener('click', async () => {
      if (!confirm('همه اتصالات باز sing-box قطع شوند؟')) return;
      try { await api('/api/connections/kill', { method: 'POST', body: JSON.stringify({ id: 'all' }) }); toast('همه اتصالات قطع شدند'); loadLiveConnections(); } catch (e) { toast(e.message, 'err'); }
    });
  }
  if ($('conns-tbody')) {
    $('conns-tbody').addEventListener('click', async (e) => {
      const k = e.target.closest('[data-conn-kill]');
      const b = e.target.closest('[data-conn-blk]');
      if (k) {
        try { await api('/api/connections/kill', { method: 'POST', body: JSON.stringify({ id: k.dataset.connKill }) }); toast('اتصال قطع شد'); loadLiveConnections(); } catch (err) { toast(err.message, 'err'); }
      } else if (b) {
        try {
          await api('/api/connections/block-domain', { method: 'POST', body: JSON.stringify({ domain: b.dataset.connBlk, conn_id: b.dataset.connId }) });
          toast(`دامنه ${b.dataset.connBlk} مسدود و اتصال قطع شد`);
          loadLiveConnections();
        } catch (err) { toast(err.message, 'err'); }
      }
    });
  }

  // --- OFFLINE ZERO-CDN SVG WORLD MAP ---
  async function loadGeoMap() {
    const svg = $('geomap-svg');
    if (!svg) return;
    try {
      const d = await api('/api/geomap');
      const W = 960, H = 440;
      const proj = (lat, lon) => ({
        x: Math.round(((lon + 180) / 360) * W * 10) / 10,
        y: Math.round(((90 - lat) / 180) * H * 10) / 10,
      });
      // Lightweight offline stylized continent silhouettes (Zero-CDN)
      const continents = [
        'M 70,70 L 230,55 L 285,115 L 250,185 L 185,200 L 145,175 L 95,130 Z',          // North America
        'M 220,215 L 290,225 L 325,295 L 280,395 L 250,380 L 235,295 Z',               // South America
        'M 440,65 L 550,55 L 580,105 L 535,140 L 465,135 L 445,105 Z',                 // Europe
        'M 455,155 L 555,155 L 600,235 L 555,345 L 495,335 L 465,245 L 440,195 Z',     // Africa
        'M 565,55 L 820,65 L 855,145 L 785,220 L 680,210 L 605,175 L 560,125 Z',       // Asia
        'M 755,275 L 855,275 L 875,345 L 805,365 L 745,330 Z',                         // Australia
      ];
      let grid = '';
      for (let gx = 80; gx < W; gx += 80) grid += `<line x1="${gx}" y1="0" x2="${gx}" y2="${H}" stroke="var(--border)" stroke-width="0.6" stroke-dasharray="3 4" />`;
      for (let gy = 73; gy < H; gy += 73) grid += `<line x1="0" y1="${gy}" x2="${W}" y2="${gy}" stroke="var(--border)" stroke-width="0.6" stroke-dasharray="3 4" />`;

      const land = continents.map((p) => `<path d="${p}" fill="rgba(148,163,184,0.14)" stroke="rgba(148,163,184,0.32)" stroke-width="1" />`).join('');
      const arcsSVG = (d.arcs || []).map((a) => {
        const p1 = proj(a.from_lat, a.from_lon), p2 = proj(a.to_lat, a.to_lon);
        const mx = (p1.x + p2.x) / 2, my = Math.min(p1.y, p2.y) - 34;
        const col = a.kind === 'tor' ? '#a855f7' : a.kind === 'attack' ? '#ef4444' : '#38bdf8';
        return `<path d="M ${p1.x} ${p1.y} Q ${mx} ${my} ${p2.x} ${p2.y}" fill="none" stroke="${col}" stroke-width="2.2" stroke-dasharray="6 4" opacity="0.9" />`;
      }).join('');
      const ptsSVG = (d.points || []).map((pt) => {
        const p = proj(pt.lat, pt.lon);
        const col = pt.kind === 'tor' ? '#a855f7' : pt.kind === 'attacker' ? '#ef4444' : pt.kind === 'server' ? '#10b981' : '#38bdf8';
        return `<g transform="translate(${p.x},${p.y})">
          <circle r="10" fill="${col}" opacity="0.18" />
          <circle r="4.5" fill="${col}" stroke="#0b1120" stroke-width="1.2" />
          <text x="8" y="-5" fill="var(--text)" font-size="10.5" font-weight="600">${esc(pt.label)}</text>
          ${pt.sub ? `<text x="8" y="8" fill="var(--muted)" font-size="9" font-family="monospace">${esc(pt.sub)}</text>` : ''}
        </g>`;
      }).join('');
      svg.innerHTML = `${grid}${land}${arcsSVG}${ptsSVG}`;
    } catch (_) {}
  }
  if ($('btn-gmap-refresh')) $('btn-gmap-refresh').addEventListener('click', loadGeoMap);

  // --- REAL THROUGHPUT & JITTER BENCHMARK ---
  async function loadBenchmark() {
    try {
      const d = await api('/api/benchmark');
      renderBenchmark(d.history || []);
    } catch (_) {}
  }
  function renderBenchmark(hist) {
    const el = $('bench-latest');
    const mw = $('bench-matrix-wrap');
    const mtb = $('bench-matrix-tbody');
    if (!el) return;
    const speedRec = hist.find((x) => x.mode !== 'hops_matrix');
    const matRec = hist.find((x) => x.mode === 'hops_matrix');
    if (speedRec) {
      el.innerHTML = `
        <div class="kv-row"><span class="muted">آخرین تست سرعت (${esc(speedRec.target)})</span><span class="mono c-ok" dir="ltr">${speedRec.error ? 'ERR: ' + esc(speedRec.error) : `${speedRec.down_mbps} Mbps · TTFB ${speedRec.ttfb_ms}ms`}</span></div>
        <div class="kv-row"><span class="muted">زمان تست</span><span class="mono small muted" dir="ltr">${esc(speedRec.at)} · ${fmtBytes(speedRec.bytes_read || 0)}</span></div>
      `;
    } else {
      el.innerHTML = `<div class="muted small">برای اندازه‌گیری سرعت واقعی، یکی از دکمه‌های تست بالا را بزنید.</div>`;
    }
    if (matRec && Array.isArray(matRec.hops) && matRec.hops.length && mw && mtb) {
      mw.classList.remove('hidden');
      mtb.innerHTML = matRec.hops.map((h) => `
        <tr>
          <td class="mono">${esc(h.profile)}</td>
          <td><span class="tag mono">${esc(h.country || '—')}</span></td>
          <td><span class="tag mono">${esc(h.kind)}</span></td>
          <td class="mono" dir="ltr">${h.avg_ms >= 0 ? h.avg_ms + ' ms' : 'FAIL'}</td>
          <td class="mono" dir="ltr">${h.jitter_ms >= 0 ? '±' + h.jitter_ms + ' ms' : '—'}</td>
          <td class="mono ${h.loss_pct > 0 ? 'c-err' : 'c-ok'}">${h.loss_pct}%</td>
          <td class="mono ${h.score >= 75 ? 'c-ok' : h.score >= 45 ? 'c-warn' : 'c-err'}">${h.score}/100</td>
        </tr>`).join('');
    }
  }
  document.querySelectorAll('[data-bench-run]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const mode = btn.dataset.benchRun;
      const orig = btn.textContent;
      btn.disabled = true;
      btn.textContent = 'در حال تست…';
      try {
        const r = await api('/api/benchmark/run', { method: 'POST', body: JSON.stringify({ mode }) });
        toast(mode === 'hops_matrix' ? 'ماتریس Jitter و پکت‌لاس آماده شد' : `سرعت دانلود: ${r.record.down_mbps} Mbps (TTFB ${r.record.ttfb_ms}ms)`);
        renderBenchmark(r.history || []);
      } catch (err) { toast(err.message, 'err'); }
      finally { btn.disabled = false; btn.textContent = orig; }
    });
  });

  // --- HONEYPOT & CANARY TRAPS ---
  async function loadHoneypot() {
    try {
      const d = await api('/api/opsec/honeypot');
      const c = d.config || {};
      if ($('hp-pill')) {
        $('hp-pill').className = `pill ${c.enabled ? 'pill-ok' : 'pill-muted'}`;
        $('hp-pill').textContent = c.enabled ? `ARMED (${(d.active_ports || []).length} TCP + ${(c.canary_paths || []).length} HTTP)` : 'OFF';
      }
      if ($('hp-en')) $('hp-en').checked = !!c.enabled;
      if ($('hp-autoban')) $('hp-autoban').checked = !!c.auto_ban;
      if ($('hp-ports')) $('hp-ports').value = (c.trap_ports || []).join(', ');
      if ($('hp-paths')) $('hp-paths').value = (c.canary_paths || []).join(', ');
      const hits = d.hits || [];
      if ($('hp-hits-list')) {
        $('hp-hits-list').innerHTML = hits.length ? hits.map((h) => `
          <div class="check-row"><span class="small"><strong class="mono">${esc(h.at)}</strong> [${esc(h.kind)}] <span class="mono c-err" dir="ltr">${esc(h.ip)}</span> → <span class="mono" dir="ltr">${esc(h.target)}</span></span><span class="pill ${h.banned ? 'pill-err' : 'pill-warn'}">${h.banned ? 'AUTO-BANNED' : 'TRAPPED'}</span></div>`).join('')
          : `<div class="muted small">هنوز هیچ مهاجمی وارد تله‌های هانی‌پات نشده است.</div>`;
      }
    } catch (_) {}
  }
  if ($('hp-form')) {
    $('hp-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('/api/opsec/honeypot/save', {
          method: 'POST',
          body: JSON.stringify({
            enabled: $('hp-en').checked,
            auto_ban: $('hp-autoban').checked,
            trap_ports: $('hp-ports').value,
            canary_paths: $('hp-paths').value,
          }),
        });
        toast('تله‌های هانی‌پات ذخیره و فعال شدند');
        loadHoneypot();
      } catch (err) { toast(err.message, 'err'); }
    });
  }
  if ($('btn-hp-clear')) {
    $('btn-hp-clear').addEventListener('click', async () => {
      try { await api('/api/opsec/honeypot/clear', { method: 'POST', body: JSON.stringify({}) }); toast('لاگ هانی‌پات پاک شد'); loadHoneypot(); } catch (err) { toast(err.message, 'err'); }
    });
  }

  // Boot
  applyPrefs();
  api('/api/auth/me').then((d) => {
    state.version = d.version || state.version;
    $('auth-version').textContent = 'v' + state.version;
    if (d.authenticated) {
      state.user = d.username;
      state.csrf = d.csrf || '';
      showApp();
    } else {
      showAuth();
    }
  }).catch(showAuth);
})();
