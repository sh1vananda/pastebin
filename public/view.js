(async function () {
  const id = location.pathname.split('/').pop();
  const res = await fetch(`/api/pastes/${id}`);
  if (!res.ok) {
    document.getElementById('code').textContent = 'Not found or expired';
    return;
  }
  const p = await res.json();
  document.getElementById('title').textContent = p.title || `Paste ${p.id}`;
  const codeEl = document.getElementById('code');
  codeEl.textContent = p.content;
  if (p.language) {
    codeEl.classList.add(p.language);
  }
  if (window.hljs) {
    hljs.highlightElement(codeEl);
  }
  const meta = [];
  meta.push(`Created: ${new Date(p.createdAt).toLocaleString()}`);
  if (p.expiresAt) meta.push(`Expires: ${new Date(p.expiresAt).toLocaleString()}`);
  document.getElementById('meta').textContent = meta.join(' • ');
})();
