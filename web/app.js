async function j(url, opts) {
  const r = await fetch(url, opts);
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

async function refreshHealth() {
  const h = await j('/api/health');
  const s = await j('/api/stats');
  document.getElementById('health').textContent =
    `健康=${h.ok} 序号=${h.head_seq} 半提交=${h.pending} 副本=${h.replicas} 法定写=${s.quorum_write}`;
}

async function refreshEntries() {
  const rows = await j('/api/entries');
  document.getElementById('entries').textContent = JSON.stringify(rows, null, 2);
}

document.getElementById('refresh').onclick = async () => {
  await refreshHealth();
  await refreshEntries();
};

document.getElementById('append').onclick = async () => {
  const key = document.getElementById('key').value;
  const value = document.getElementById('value').value;
  const out = await j('/api/append', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ key, value })
  });
  document.getElementById('append-out').textContent = JSON.stringify(out, null, 2);
  await refreshHealth();
  await refreshEntries();
};

document.getElementById('read').onclick = async () => {
  const key = document.getElementById('read-key').value;
  const level = document.getElementById('level').value;
  const out = await j('/api/read?key=' + encodeURIComponent(key) + '&level=' + level);
  document.getElementById('read-out').textContent = JSON.stringify(out, null, 2);
};

refreshHealth();
refreshEntries();
