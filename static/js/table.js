function startEdit(btn) {
	const row = document.getElementById(btn.dataset.type + '-row-' + btn.dataset.id);
	if (row) row.classList.add('editing');
}

function cancelEdit(btn) {
	const row = document.getElementById(btn.dataset.type + '-row-' + btn.dataset.id);
	if (row) row.classList.remove('editing');
}

// dark mode
function toggleDark() {
  document.documentElement.classList.toggle('dark');
  localStorage.setItem('dark', document.documentElement.classList.contains('dark'));
  updateDarkBtn();
}

function updateDarkBtn() {
  const btn = document.querySelector('.dark-toggle');
  if (btn) btn.textContent = document.documentElement.classList.contains('dark') ? '☀️' : '🌙';
}

// applica al caricamento
if (localStorage.getItem('dark') === 'true') {
  document.documentElement.classList.add('dark');
}
document.addEventListener('DOMContentLoaded', updateDarkBtn);