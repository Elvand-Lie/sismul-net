// Small browser helpers. The CSP forbids inline scripts, so behaviour lives here.
'use strict';

// HTMX requests carry the session CSRF token in a header instead of a form field.
document.addEventListener('htmx:configRequest', (event) => {
  const meta = document.querySelector('meta[name="csrf-token"]');
  if (meta) event.detail.headers['X-CSRF-Token'] = meta.content;
});

// The "device created" page is the answer to a form POST. Point the address bar at the
// device's own page so a refresh opens it instead of resubmitting the form (which would
// create a second device). The one-time configuration stays on screen.
const devicePage = document.querySelector('[data-device-page]');
if (devicePage && document.getElementById('client-config')) {
  history.replaceState(null, '', devicePage.getAttribute('href'));
}

document.addEventListener('click', (event) => {
  // Confirm destructive plain-form actions (HTMX buttons use hx-confirm).
  const confirmButton = event.target.closest('[data-confirm]');
  if (confirmButton && !window.confirm(confirmButton.dataset.confirm)) {
    event.preventDefault();
    return;
  }

  const config = document.getElementById('client-config');
  if (!config) return;

  // The configuration is downloaded from page memory; no URL ever serves it.
  if (event.target.closest('[data-download-config]')) {
    // Not text/plain: Android Chrome would save it as .conf.txt, which WireGuard won't import.
    const url = URL.createObjectURL(new Blob([config.value], { type: 'application/octet-stream' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = config.dataset.filename;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  const copyButton = event.target.closest('[data-copy-config]');
  if (copyButton && navigator.clipboard) {
    navigator.clipboard.writeText(config.value).then(() => {
      copyButton.textContent = 'Tersalin';
      setTimeout(() => { copyButton.textContent = 'Salin'; }, 2000);
    });
  }
});
