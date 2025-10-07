async function createPaste(e) {
  e.preventDefault();
  const form = e.target;
  const data = {
    title: form.title.value.trim(),
    content: form.content.value,
    language: form.language.value.trim() || undefined,
    ttlSeconds: parseInt(form.ttl.value, 10) || 0,
  };
  const res = await fetch('/api/pastes', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  if (!res.ok) {
    alert('Failed to create paste');
    return;
  }
  const json = await res.json();
  const list = document.getElementById('urls');
  list.innerHTML = '';
  json.urls.forEach((u, i) => {
    const li = document.createElement('li');
    const a = document.createElement('a');
    a.href = u;
    a.textContent = u + (i === 0 ? ' (copied by CLI)' : '');
    li.appendChild(a);
    list.appendChild(li);
  });
  document.getElementById('result').hidden = false;
}

document.getElementById('pasteForm')?.addEventListener('submit', createPaste);
