function openModal(crossingID, date, arrivalTime, departureTime, vesselName,
                   moorings, notes, confirmed, isLate, confirmedAt, entryUserID) {
  const c = CROSSINGS[crossingID];

  // nascondi errori precedenti
  const errEl = document.getElementById('modal-error');
  if (errEl) errEl.style.display = 'none';

  document.getElementById('modal-crossing-id').value = crossingID;
  document.getElementById('modal-date').value        = date;
  document.getElementById('modal-title').textContent =
    'Corsa del ' + date.split('-').reverse().join('/') + ' — ' + arrivalTime + '/' + departureTime;

  const timesEl = document.getElementById('modal-times');
  if (timesEl) timesEl.style.display = 'none';

  // mezzo
  const vesselSelect = document.getElementById('modal-vessel');
  for (let opt of vesselSelect.options) { opt.selected = false; }
  if (vesselName) {
    for (let opt of vesselSelect.options) {
      if (opt.text === vesselName) { opt.selected = true; break; }
    }
  } else if (c && c.defaultVesselID) {
    for (let opt of vesselSelect.options) {
      if (opt.value == c.defaultVesselID) { opt.selected = true; break; }
    }
  }

  // ormeggiatore — usa entryUserID se > 0, altrimenti il default della corsa
  const effectiveUserID = (entryUserID && entryUserID > 0) ? entryUserID : (c ? c.userID : 0);

  const userView   = document.getElementById('modal-user-view');
  const userSelect = document.getElementById('modal-user-select');

  if (IS_ADMIN) {
    userView.style.display   = 'none';
    userSelect.style.display = '';
    for (let opt of userSelect.options) {
      opt.selected = (opt.value == effectiveUserID);
    }
  } else {
    // per lo user mostra il nome corretto
    let userName = c ? c.userFullName : '—';
    if (entryUserID && entryUserID > 0) {
      const opt = userSelect.querySelector(`option[value="${entryUserID}"]`);
      if (opt) userName = opt.textContent.trim();
    }
    userView.textContent   = userName || '—';
    userView.style.display = '';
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
  const adminActions  = document.getElementById('modal-admin-actions');
  const userActions   = document.getElementById('modal-user-actions');

  if (IS_ADMIN) {
    form.style.display          = '';
    confirmedView.style.display = 'none';
    if (adminActions) adminActions.style.display = '';
    if (userActions)  userActions.style.display  = 'none';
  } else if (confirmed) {
    form.style.display          = 'none';
    confirmedView.style.display = '';
    document.getElementById('cv-vessel').textContent   = vesselName || '—';
    document.getElementById('cv-moorings').textContent = moorings + 'x';
    document.getElementById('cv-notes').textContent    = notes || '—';
    const cvAt = document.getElementById('cv-confirmed-at');
    if (cvAt) cvAt.textContent = confirmedAt || '—';
  } else {
    form.style.display          = '';
    confirmedView.style.display = 'none';
    if (adminActions) adminActions.style.display = 'none';
    if (userActions)  userActions.style.display  = '';
  }

  document.getElementById('cell-modal').style.display = 'flex';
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
  el.textContent  = msg;
  el.style.display = '';
}

function onEntrySubmit(event) {
  if (event.detail.successful && event.detail.xhr.status === 200) {
    closeModal();
    location.reload();
  } else {
    const msg = event.detail.xhr.responseText || 'Errore durante il salvataggio.';
    showModalError(msg);
  }
}