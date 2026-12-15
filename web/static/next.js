// Carry ?next= through the login/register forms and the links between them.
const next = new URLSearchParams(location.search).get('next') || ''
document.querySelector('[name=next]').value = next
// post back to the same URL so a failed attempt (wrong password) re-renders with ?next= intact
if (next) document.querySelector('[name=next]').form.action = location.pathname + location.search
if (next) document.querySelectorAll('a[href="/login"],a[href="/register"]').forEach(a => a.href += '?next=' + encodeURIComponent(next))
