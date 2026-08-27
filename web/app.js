(function () {
  async function fetchJson(url) {
    const response = await fetch(url);
    return response.json();
  }

  function stat(label, value, extra) {
    return '<div class="stat"><div class="label">' + label + '</div><div class="value ' + (extra || '') + '">' + value + '</div></div>';
  }

  async function loadState() {
    return fetchJson('/api/state');
  }

  async function runOp(url) {
    const result = await fetchJson(url);
    if (result.ok) {
      window.alert('操作成功');
    } else {
      window.alert('操作失败: ' + result.error);
    }
    refreshCurrent();
  }

  function refreshCurrent() {
    const path = window.location.pathname;
    if (path === '/uht') {
      renderUht();
    } else if (path === '/tanks') {
      renderTanks();
    } else if (path === '/cleaning') {
      renderCleaning();
    } else if (path === '/alarms') {
      renderAlarms();
    } else {
      renderOverview();
    }
  }

  async function renderOverview() {
    const state = await loadState();
    const box = document.getElementById('state-grid');
    const sterilizer = state.sterilizer || {};
    box.innerHTML =
      stat('产线状态', state.state) +
      stat('灭菌段状态', sterilizer.state) +
      stat('UHT 温度', sterilizer.ramp_temp + ' °C') +
      stat('保温管温度', state.tube_temp + ' °C') +
      stat('保温管闩锁', state.tube_latched ? '锁止' : '释放', state.tube_latched ? 'bad' : 'ok') +
      stat('流向', state.tube_diverting ? '分流' : '正向', state.tube_diverting ? 'bad' : 'ok') +
      stat('无菌罐液位', state.tank_level + ' L') +
      stat('CIP 泵', state.cip_running ? '运行' : '停止') +
      stat('CIP 告警', state.cip_alarm ? '激活' : '正常', state.cip_alarm ? 'bad' : 'ok') +
      stat('平衡罐液位', state.balance_level + ' L') +
      stat('冷却', state.cooler_stopped ? '停止' : '运行', state.cooler_stopped ? 'bad' : 'ok') +
      stat('存储条目', state.entries);
    const list = document.getElementById('alarm-list');
    list.innerHTML = state.cip_alarm ? '<li class="bad">CIP 泵告警激活</li>' : '<li>无激活告警</li>';
  }

  async function renderUht() {
    const state = await loadState();
    const sterilizer = state.sterilizer || {};
    document.getElementById('uht-state').innerHTML =
      stat('灭菌段状态', sterilizer.state) +
      stat('预热量基础温度', sterilizer.preheat_base + ' °C') +
      stat('UHT 温度', sterilizer.ramp_temp + ' °C') +
      stat('目标温度', sterilizer.target + ' °C') +
      stat('灭菌确认', sterilizer.confirmed ? '已确认' : '未确认', sterilizer.confirmed ? 'ok' : 'bad') +
      stat('流量增益', sterilizer.flow_gain) +
      stat('传感器映射版本', sterilizer.map_version) +
      stat('运行中', sterilizer.running ? '是' : '否') +
      stat('急停', sterilizer.emergency_stopped ? '触发' : '正常', sterilizer.emergency_stopped ? 'bad' : 'ok');
  }

  async function renderTanks() {
    const state = await loadState();
    const pressure = state.tank_pressure || {};
    document.getElementById('tank-state').innerHTML =
      stat('无菌罐液位', state.tank_level + ' L') +
      stat('可补料容量', state.tank_refill + ' L') +
      stat('罐压', pressure.ok ? '正常' : '异常', pressure.ok ? 'ok' : 'bad') +
      stat('进料阀闩锁', state.cip_latch ? '锁止' : '释放', state.cip_latch ? 'bad' : 'ok') +
      stat('平衡罐液位', state.balance_level + ' L') +
      stat('进料泵', state.intake_running ? '运行' : '停止') +
      stat('平衡罐进料', state.feeder_running ? '运行' : '停止');
  }

  async function renderCleaning() {
    const state = await loadState();
    document.getElementById('cleaning-state').innerHTML =
      stat('CIP 泵', state.cip_running ? '运行' : '停止') +
      stat('CIP 告警', state.cip_alarm ? '激活' : '正常', state.cip_alarm ? 'bad' : 'ok') +
      stat('泵闩锁', state.cip_latch ? '锁止' : '释放', state.cip_latch ? 'bad' : 'ok') +
      stat('循环次数', state.cip_cycles) +
      stat('清洗温度确认', state.sterilizer.cleaning_temp_ok ? '已确认' : '未确认', state.sterilizer.cleaning_temp_ok ? 'ok' : 'bad') +
      stat('灭菌段状态', state.sterilizer.state);
  }

  async function renderAlarms() {
    const state = await loadState();
    const table = document.getElementById('alarm-table');
    table.innerHTML = state.cip_alarm ? '<li class="bad">CIP 泵告警激活</li>' : '<li>无激活告警</li>';
    const audit = await fetchJson('/api/audit');
    document.getElementById('audit-table').textContent = JSON.stringify(audit, null, 2);
  }

  window.UHTLine = {
    renderOverview: renderOverview,
    renderUht: renderUht,
    renderTanks: renderTanks,
    renderCleaning: renderCleaning,
    renderAlarms: renderAlarms,
    runOp: runOp
  };
})();
