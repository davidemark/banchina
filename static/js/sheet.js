function openModal(crossingID, date, arrivalTime, departureTime, vesselName,
                   moorings, notes, confirmed, isLate, confirmedAt,
                   entryUserID, cancelled) {
  const c = CROSSINGS[crossingID];

  const errEl = document.getElementById('modal-error');
  if (errEl) errEl.style.display = 'none';

  document.getElementById('modal-crossing-id').value = crossingID;
  document.getElementById('modal-date').value        = date;
  document.getElementById('modal-cancelled').value   = '0';
  document.getElementById('modal-title').textContent =
    'Corsa del ' + date.split('-').reverse().join('/') +
    ' — ' + arrivalTime + '/' + departureTime;

  // mezzo
  const vesselSelect = document.getElementById('modal-vessel');
  for (let opt of vesselSelect.options) { opt.selected = false; }
  if (vesselName) {
    for (let opt of vesselSelect.options) {
      if (opt.text === vesselName) { opt.selected = true; break; }
    }
  } else if (c && c.defaultVesselID) {
    for (let opt of vesselSelect.options) {
      if (!opt.value) continue;
      if (parseInt(opt.value) === parseInt(c.defaultVesselID)) {
        opt.selected = true; break;
      }
    }
  }

  // ormeggiatore
  const effectiveUserID = parseInt(
    (entryUserID && entryUserID > 0) ? entryUserID : CURRENT_USER_ID
  ) || 0;

  const userView   = document.getElementById('modal-user-view');
  const userSelect = document.getElementById('modal-user-select');

  if (IS_ADMIN) {
    userView.style.display   = 'none';
    userSelect.style.display = '';
    for (let opt of userSelect.options) { opt.selected = false; }
    for (let opt of userSelect.options) {
      if (!opt.value) continue;
      if (parseInt(opt.value) === effectiveUserID) {
        opt.selected = true; break;
      }
    }
  } else {
    userView.textContent     = CURRENT_USER_NAME;
    userView.style.display   = '';
    userSelect.style.display = 'none';
  }

  document.getElementById('modal-moorings').value = moorings || 1;
  document.getElementById('modal-notes').value    = notes || '';

  const lateEl = document.getElementById('modal-late-warning');
  if (lateEl) lateEl.style.display = isLate ? '' : 'none';

  const confirmedAtEl = document.getElementById('modal-confirmed-at');
  if (confirmedAtEl) {
    if (confirmedAt) {
      confirmedAtEl.textContent   = 'Confermato alle ' + confirmedAt;
      confirmedAtEl.style.display = '';
    } else {
      confirmedAtEl.style.display = 'none';
    }
  }

  const form          = document.getElementById('modal-form');
  const confirmedView = document.getElementById('modal-confirmed-view');
  const cancelledView = document.getElementById('modal-cancelled-view');
  const adminActions  = document.getElementById('modal-admin-actions');
  const userActions   = document.getElementById('modal-user-actions');

  form.style.display          = '';
  confirmedView.style.display = 'none';
  cancelledView.style.display = 'none';
  if (adminActions) adminActions.style.display = 'none';
  if (userActions)  userActions.style.display  = 'none';

  if (cancelled) {
    if (IS_ADMIN) {
      form.style.display = '';
      if (adminActions) adminActions.style.display = '';
    } else {
      form.style.display          = 'none';
      cancelledView.style.display = '';
      const notesEl = document.getElementById('cv-cancelled-notes');
      if (notesEl) notesEl.textContent = notes || '';
    }
  } else if (IS_ADMIN) {
    if (adminActions) adminActions.style.display = '';
  } else if (confirmed) {
    form.style.display          = 'none';
    confirmedView.style.display = '';
    document.getElementById('cv-vessel').textContent   = vesselName || '—';
    document.getElementById('cv-moorings').textContent = moorings + 'x';
    document.getElementById('cv-notes').textContent    = notes || '—';
    const cvAt = document.getElementById('cv-confirmed-at');
    if (cvAt) cvAt.textContent = confirmedAt || '—';
  } else {
    if (userActions) userActions.style.display = '';
  }

  document.getElementById('cell-modal').style.display = 'flex';
}

function submitModal(confirmedValue) {
  const crossingID = document.getElementById('modal-crossing-id').value;
  const date       = document.getElementById('modal-date').value;
  const cancelled  = document.getElementById('modal-cancelled').value;
  const moorings   = document.getElementById('modal-moorings').value;
  const notes      = document.getElementById('modal-notes').value;
  const vesselSel  = document.getElementById('modal-vessel');
  const userSel    = document.getElementById('modal-user-select');

  const vesselID = vesselSel ? vesselSel.value : '';
  const userID   = (userSel && userSel.style.display !== 'none') ? userSel.value : '';

  const params = new URLSearchParams({
    crossing_id: crossingID,
    date:        date,
    confirmed:   confirmedValue,
    cancelled:   cancelled,
    moorings:    moorings,
    notes:       notes,
    vessel_id:   vesselID,
    user_id:     userID,
  });

  fetch('/turni/entry', {
    method:  'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body:    params.toString(),
  })
  .then(resp => {
    if (resp.ok) {
      closeModal();
      const base = window.location.pathname + window.location.search;
      const sep  = base.includes('?') ? '&' : '?';
      window.location.href = base + sep + '_=' + Date.now();
    } else {
      return resp.text().then(msg => showModalError(msg || 'Errore durante il salvataggio.'));
    }
  })
  .catch(err => {
    console.error('fetch error:', err);
    showModalError('Errore di rete.');
  });
}

function setCancelled() {
  document.getElementById('modal-cancelled').value = '1';
  document.getElementById('modal-moorings').value  = '0';
  const notesEl = document.getElementById('modal-notes');
  if (!notesEl.value) notesEl.value = 'Corsa annullata';
  submitModal('1');
}

function closeModal() {
  document.getElementById('cell-modal').style.display = 'none';
}

function closeModalOutside(e) {
  if (e.target.id === 'cell-modal') closeModal();
}

function showModalError(msg) {
  let el = document.getElementById('modal-error');
  if (!el) {
    el = document.createElement('div');
    el.id = 'modal-error';
    el.className = 'modal-error';
    const adminActions = document.getElementById('modal-admin-actions');
    const userActions  = document.getElementById('modal-user-actions');
    const actions = (adminActions && adminActions.style.display !== 'none')
      ? adminActions : userActions;
    if (actions) actions.parentNode.insertBefore(el, actions);
  }
  el.textContent   = msg;
  el.style.display = '';
}