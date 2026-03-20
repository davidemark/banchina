function openModal(crossingID, date, arrivalTime, departureTime, vesselName, moorings, notes, confirmed, isLate, confirmedAt) {
  const c = CROSSINGS[crossingID];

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

  // ormeggiatore
  const userView   = document.getElementById('modal-user-view');
  const userSelect = document.getElementById('modal-user-select');
  if (c) userView.textContent = c.userFullName || '—';

  if (IS_ADMIN) {
    userView.style.display   = 'none';
    userSelect.style.display = '';
    if (c) {
      for (let opt of userSelect.options) {
        opt.selected = (opt.value == c.userID);
      }
    }
  } else {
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

function onEntrySubmit(event) {
  if (event.detail.successful) {
    closeModal();
    location.reload();
  } else {
    alert('Errore durante il salvataggio. Controlla i dati.');
  }
}