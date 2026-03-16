function startEdit(btn) {
	const row = document.getElementById(btn.dataset.type + '-row-' + btn.dataset.id);
	if (row) row.classList.add('editing');
}

function cancelEdit(btn) {
	const row = document.getElementById(btn.dataset.type + '-row-' + btn.dataset.id);
	if (row) row.classList.remove('editing');
}