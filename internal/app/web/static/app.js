(function () {
  const log = document.getElementById('log');
  if (!log || typeof EventSource === 'undefined') return;
  const line = (text, cls) => {
    const el = document.createElement('div');
    el.className = 'logline ' + (cls || '');
    el.textContent = text;
    log.prepend(el);
    while (log.children.length > 60) log.lastChild.remove();
  };
  const es = new EventSource('/api/events');
  es.onmessage = (e) => line(e.data);
  es.addEventListener('action', (e) => line(e.data, 'muted'));
  es.onerror = () => line('event stream reconnecting...', 'muted');
})();
