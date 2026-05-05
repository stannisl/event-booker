package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) UserPage(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(userHTML))
}

func (h *Handler) AdminPage(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(adminHTML))
}

const adminHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>EventBooker Admin</title>
  <style>
    body { font-family: Arial, sans-serif; margin: 24px; color: #182026; background: #f6f7f9; }
    main { max-width: 1000px; margin: 0 auto; }
    form, .event { background: #fff; border: 1px solid #d8dee6; border-radius: 8px; padding: 16px; margin: 12px 0; }
    label { display: grid; gap: 6px; margin: 10px 0; }
    input { padding: 10px; border: 1px solid #b9c2cf; border-radius: 6px; }
    button { padding: 10px 14px; border: 0; border-radius: 6px; background: #146c94; color: white; cursor: pointer; }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 12px; }
    .muted { color: #607080; font-size: 14px; }
    .error { color: #a31621; }
  </style>
</head>
<body>
<main>
  <h1>Admin</h1>
  <nav><a href="/">User page</a></nav>
  <form id="create-form">
    <h2>New event</h2>
    <div class="grid">
      <label>Title <input name="title" required></label>
      <label>Date <input name="starts_at" type="datetime-local" required></label>
      <label>Seats <input name="capacity" type="number" min="1" value="10" required></label>
      <label>Booking TTL, minutes <input name="booking_ttl_minutes" type="number" min="1" value="15"></label>
    </div>
    <button type="submit">Create</button>
    <p id="message" class="muted"></p>
  </form>
  <section>
    <h2>Events</h2>
    <div id="events"></div>
  </section>
</main>
<script>
const eventsBox = document.querySelector('#events');
const message = document.querySelector('#message');

async function api(url, options) {
  const response = await fetch(url, options);
  const data = await response.json().catch(function () { return {}; });
  if (!response.ok) throw new Error(data.error || 'request failed');
  return data;
}

function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, function (char) {
    return ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#039;' })[char];
  });
}

function formatDate(value) {
  return new Date(value).toLocaleString();
}

async function loadEvents() {
  const data = await api('/events');
  eventsBox.innerHTML = data.events.map(function (event) {
    return '<article class="event">' +
      '<h3>#' + event.id + ' ' + escapeHtml(event.title) + '</h3>' +
      '<p>' + formatDate(event.starts_at) + '</p>' +
      '<p>Free seats: <b>' + event.free_seats + '</b> of ' + event.capacity + '</p>' +
      '<p>Pending: ' + event.pending_bookings + '; confirmed: ' + event.confirmed_bookings + '</p>' +
      '<p class="muted">Booking TTL: ' + event.booking_ttl_minutes + ' min.</p>' +
      '</article>';
  }).join('') || '<p class="muted">No events yet.</p>';
}

document.querySelector('#create-form').addEventListener('submit', async function (event) {
  event.preventDefault();
  const form = new FormData(event.target);
  const payload = Object.fromEntries(form.entries());
  payload.capacity = Number(payload.capacity);
  payload.booking_ttl_minutes = Number(payload.booking_ttl_minutes || 0);
  payload.starts_at = new Date(payload.starts_at).toISOString();
  try {
    const created = await api('/events', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
    message.textContent = 'Created event #' + created.id;
    message.className = 'muted';
    event.target.reset();
    await loadEvents();
  } catch (error) {
    message.textContent = error.message;
    message.className = 'error';
  }
});

loadEvents();
setInterval(loadEvents, 5000);
</script>
</body>
</html>`

const userHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>EventBooker</title>
  <style>
    body { font-family: Arial, sans-serif; margin: 24px; color: #182026; background: #f6f7f9; }
    main { max-width: 1100px; margin: 0 auto; }
    .event { background: #fff; border: 1px solid #d8dee6; border-radius: 8px; padding: 16px; margin: 12px 0; }
    .booking { border-top: 1px solid #e4e8ee; padding: 8px 0; font-size: 14px; }
    .row { display: flex; flex-wrap: wrap; gap: 8px; align-items: end; }
    label { display: grid; gap: 6px; margin: 8px 0; }
    input { padding: 10px; border: 1px solid #b9c2cf; border-radius: 6px; min-width: 180px; }
    button { padding: 10px 14px; border: 0; border-radius: 6px; background: #146c94; color: white; cursor: pointer; }
    .muted { color: #607080; font-size: 14px; }
    .error { color: #a31621; }
    .ok { color: #176b3a; }
  </style>
</head>
<body>
<main>
  <h1>EventBooker</h1>
  <nav><a href="/admin">Admin page</a></nav>
  <p id="message" class="muted"></p>
  <section id="events"></section>
</main>
<script>
const eventsBox = document.querySelector('#events');
const message = document.querySelector('#message');

async function api(url, options) {
  const response = await fetch(url, options);
  const data = await response.json().catch(function () { return {}; });
  if (!response.ok) throw new Error(data.error || 'request failed');
  return data;
}

function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, function (char) {
    return ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#039;' })[char];
  });
}

function formatDate(value) {
  return new Date(value).toLocaleString();
}

function statusText(status) {
  return { pending: 'pending payment', confirmed: 'confirmed', cancelled: 'cancelled' }[status] || status;
}

async function loadEvents() {
  const list = await api('/events');
  const details = await Promise.all(list.events.map(function (event) {
    return api('/events/' + event.id);
  }));
  eventsBox.innerHTML = details.map(function (event) {
    const bookings = event.bookings.map(function (booking) {
      return '<div class="booking">' +
        'Booking #' + booking.id + ': ' + escapeHtml(booking.user_name) + ', ' + escapeHtml(booking.user_email) + ', ' + statusText(booking.status) +
        ' <span class="muted">until ' + formatDate(booking.expires_at) + '</span>' +
        '</div>';
    }).join('') || '<p class="muted">No bookings.</p>';
    return '<article class="event">' +
      '<h2>#' + event.id + ' ' + escapeHtml(event.title) + '</h2>' +
      '<p>' + formatDate(event.starts_at) + '</p>' +
      '<p>Free seats: <b>' + event.free_seats + '</b> of ' + event.capacity + '. Pending: ' + event.pending_bookings + '. Confirmed: ' + event.confirmed_bookings + '.</p>' +
      '<form class="row book-form" data-event-id="' + event.id + '">' +
        '<label>Name <input name="user_name" required></label>' +
        '<label>Email <input name="user_email" type="email" required></label>' +
        '<button type="submit">Book</button>' +
      '</form>' +
      '<form class="row confirm-form" data-event-id="' + event.id + '">' +
        '<label>Booking ID <input name="booking_id" type="number" min="1" required></label>' +
        '<label>Email <input name="user_email" type="email"></label>' +
        '<button type="submit">Confirm</button>' +
      '</form>' +
      '<div>' + bookings + '</div>' +
    '</article>';
  }).join('') || '<p class="muted">No events yet.</p>';
}

eventsBox.addEventListener('submit', async function (event) {
  event.preventDefault();
  const form = event.target;
  const eventID = form.dataset.eventId;
  const payload = Object.fromEntries(new FormData(form).entries());
  try {
    let result;
    if (form.classList.contains('book-form')) {
      result = await api('/events/' + eventID + '/book', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      message.textContent = 'Booking #' + result.id + ' created until ' + formatDate(result.expires_at);
    } else {
      payload.booking_id = Number(payload.booking_id);
      result = await api('/events/' + eventID + '/confirm', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      message.textContent = 'Booking #' + result.id + ': ' + statusText(result.status);
    }
    message.className = 'ok';
    form.reset();
    await loadEvents();
  } catch (error) {
    message.textContent = error.message;
    message.className = 'error';
  }
});

loadEvents();
setInterval(loadEvents, 5000);
</script>
</body>
</html>`
