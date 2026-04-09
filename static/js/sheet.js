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
  const userView   = document.getElementById('modal-user-view');

  const vesselID   = vesselSel ? vesselSel.value : '';
  const vesselName = vesselSel && vesselSel.selectedIndex >= 0
    ? vesselSel.options[vesselSel.selectedIndex].text : '';
  const userID     = (userSel && userSel.style.display !== 'none') ? userSel.value : '';
  const userName   = (userSel && userSel.style.display !== 'none' && userSel.selectedIndex >= 0)
    ? userSel.options[userSel.selectedIndex].text
    : (userView ? userView.textContent.trim() : '');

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
      updateCell(
        crossingID, date,
        cancelled === '1',
        confirmedValue === '1',
        vesselName,
        userName,
        parseInt(moorings)
      );
    } else {
      return resp.text().then(msg => showModalError(msg || 'Errore durante il salvataggio.'));
    }
  })
  .catch(() => showModalError('Errore di rete.'));
}

function updateCell(crossingID, date, cancelled, confirmed, vesselName, userName, moorings) {
  const cells = document.querySelectorAll('td.cell[onclick]');

  for (const cell of cells) {
    const onclick = cell.getAttribute('onclick') || '';
    const matchID   = new RegExp('openModal\\(\\s*' + crossingID + '\\s*,').test(onclick);
    const matchDate = onclick.includes("'" + date + "'");
    if (!matchID || !matchDate) continue;

    // aggiorna classe
    cell.classList.remove(
      'cell-confirmed', 'cell-cancelled', 'cell-partial',
      'cell-late', 'cell-empty-active'
    );
    if (cancelled) {
      cell.classList.add('cell-cancelled');
    } else if (confirmed) {
      cell.classList.add('cell-confirmed');
    } else {
      cell.classList.add('cell-partial');
    }

    // aggiorna vessel
    const vesselEl = cell.querySelector('.cell-vessel');
    if (vesselEl) vesselEl.textContent = vesselName || '';

    // aggiorna user
    let userEl = cell.querySelector('.cell-user');
    if (!userEl && userName) {
      userEl = document.createElement('span');
      userEl.className = 'cell-user';
      const vesselUser = cell.querySelector('.cell-vessel-user');
      if (vesselUser) vesselUser.appendChild(userEl);
    }
    if (userEl) userEl.textContent = userName || '';

    // aggiorna status
    const statusEl = cell.querySelector('.cell-status');
    if (statusEl) {
      if (cancelled) {
        statusEl.innerHTML =
          '<span class="cell-cancelled-icon">✗</span>' +
          '<span class="cell-moorings">0x</span>';
      } else if (confirmed) {
        statusEl.innerHTML =
          '<span class="cell-ok">✓</span>' +
          '<span class="cell-moorings">' + moorings + 'x</span>';
      } else {
        statusEl.innerHTML = '<span class="cell-pending">…</span>';
      }
    }
    break;
  }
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