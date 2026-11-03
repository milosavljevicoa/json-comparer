// Fixed order for rendering diff groups
const KIND_ORDER = [
  'missing_in_b',
  'missing_in_a',
  'type_mismatch',
  'value_mismatch',
  'array_mismatch',
];

const KIND_LABELS = {
  missing_in_b:   'Missing in B',
  missing_in_a:   'Missing in A',
  type_mismatch:  'Type Mismatch',
  value_mismatch: 'Value Mismatch',
  array_mismatch: 'Array Mismatch',
};

function prettyPrint(id) {
  const textarea = document.getElementById(id);
  try {
    const parsed = JSON.parse(textarea.value);
    textarea.value = JSON.stringify(parsed, null, 2);
  } catch (_) {
    // Silent no-op on invalid JSON
  }
}

function showError(message) {
  const banner = document.getElementById('error-banner');
  banner.textContent = message;
  banner.style.display = 'block';
}

function hideError() {
  const banner = document.getElementById('error-banner');
  banner.style.display = 'none';
}

function renderDiff(entries) {
  const output = document.getElementById('diff-output');
  output.textContent = '';

  if (entries.length === 0) {
    const msg = document.createElement('p');
    msg.textContent = 'No differences found.';
    output.appendChild(msg);
    return;
  }

  // Group entries by kind
  const groups = {};
  for (const entry of entries) {
    if (!groups[entry.kind]) {
      groups[entry.kind] = [];
    }
    groups[entry.kind].push(entry);
  }

  // Render in fixed order
  for (const kind of KIND_ORDER) {
    if (!groups[kind]) continue;

    const heading = document.createElement('div');
    heading.className = 'diff-group-' + kind;

    const label = document.createElement('strong');
    label.textContent = KIND_LABELS[kind] || kind;
    heading.appendChild(label);
    output.appendChild(heading);

    for (const entry of groups[kind]) {
      const row = document.createElement('div');
      row.className = 'diff-row';

      const pathEl = document.createElement('span');
      pathEl.className = 'diff-path';
      pathEl.textContent = entry.path || '(root)';

      const valueAEl = document.createElement('span');
      valueAEl.className = 'diff-value diff-value-a';
      valueAEl.textContent = JSON.stringify(entry.valueA);

      const valueBEl = document.createElement('span');
      valueBEl.className = 'diff-value diff-value-b';
      valueBEl.textContent = JSON.stringify(entry.valueB);

      row.appendChild(pathEl);
      row.appendChild(valueAEl);
      row.appendChild(valueBEl);
      output.appendChild(row);
    }
  }
}

async function runCompare() {
  const a = document.getElementById('input-a').value;
  const b = document.getElementById('input-b').value;

  let response;
  try {
    response = await fetch('/compare', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ a, b }),
    });
  } catch (err) {
    showError('Network error: ' + err.message);
    return;
  }

  const data = await response.json();

  if (!response.ok) {
    showError(data.error || 'Server error');
    return;
  }

  hideError();
  renderDiff(data);
}

document.addEventListener('DOMContentLoaded', () => {
  document.getElementById('btn-pretty-a').addEventListener('click', () => prettyPrint('input-a'));
  document.getElementById('btn-pretty-b').addEventListener('click', () => prettyPrint('input-b'));
  document.getElementById('btn-compare').addEventListener('click', runCompare);
});
