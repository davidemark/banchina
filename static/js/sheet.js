function openModal(crossingID, date, vesselName, moorings, notes, confirmed, isLate) {
  const c = CROSSINGS[crossingID];

  document.getElementById('modal-crossing-id').value = crossingID;
  document.getElementById('modal-date').value        = date;
  document.getElementById('modal-title').textContent =
    'Corsa del ' + date.split('-').reverse().join('/');

  const vesselSelect = document.getElementById('modal-vessel');
  for (let opt of vesselSelect.options) {
    opt.selected = false;
    if (vesselName && opt.text === vesselName) opt.selected = true;
    else if (!vesselName && c.defaultVesselID && opt.value == c.defaultVesselID) opt.selected = true;
  }

  const userView   = document.getElementById('modal-user-view');
  const userSelect = document.getElementById('modal-user-select');
  userView.textContent = c.userFullName || '—';

  if (IS_ADMIN) {
    userView.style.display   = 'none';
    userSelect.style.display = '';
    for (let opt of userSelect.options) {
      opt.selected = (opt.value == c.userID);
    }
  } else {
    userView.style.display   = '';
    userSelect.style.display = 'none';
  }

  document.getElementById('modal-moorings').value = moorings || 1;
  document.getElementById('modal-notes').value    = notes || '';
  document.getElementById('modal-late-warning').style.display = isLate ? '' : 'none';

  const form          = document.getElementById('modal-form');
  const confirmedView = document.getElementById('modal-confirmed-view');

  if (confirmed && !IS_ADMIN) {
    form.style.display          = 'none';
    confirmedView.style.display = '';
    document.getElementById('cv-vessel').textContent   = vesselName || '—';
    document.getElementById('cv-moorings').textContent = moorings + 'x';
    document.getElementById('cv-notes').textContent    = notes || '—';
  } else {
    form.style.display          = '';
    confirmedView.style.display = 'none';
    document.getElementById('modal-submit').disabled = false;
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