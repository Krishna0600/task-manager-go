const state = { tasks: [], filter: "all" };
const elements = {
  form: document.querySelector("#task-form"),
  input: document.querySelector("#task-title"),
  message: document.querySelector("#form-message"),
  list: document.querySelector("#task-list"),
  total: document.querySelector("#total-count"),
  completed: document.querySelector("#completed-count"),
  remaining: document.querySelector("#remaining-count"),
  healthPill: document.querySelector("#health-pill"),
  healthText: document.querySelector("#health-text")
};

async function request(url, options = {}) {
  const response = await fetch(url, { headers: { "Content-Type": "application/json", ...(options.headers || {}) }, ...options });
  if (!response.ok) {
    const errorText = await response.text();
    throw new Error(errorText || `Request failed (${response.status})`);
  }
  return response.status === 204 ? null : response.json();
}

function showMessage(message = "") { elements.message.textContent = message; }

function render() {
  const completedCount = state.tasks.filter(task => task.completed).length;
  elements.total.textContent = state.tasks.length;
  elements.completed.textContent = completedCount;
  elements.remaining.textContent = state.tasks.length - completedCount;

  const visibleTasks = state.tasks.filter(task => state.filter === "all" || (state.filter === "completed" ? task.completed : !task.completed));
  if (visibleTasks.length === 0) {
    elements.list.innerHTML = `<div class="empty-state">${state.tasks.length ? "Nothing here yet." : "Your task list is clear. Add your first task above."}</div>`;
    return;
  }

  elements.list.innerHTML = visibleTasks.map(task => `
    <article class="task-row ${task.completed ? "completed" : ""}">
      <button class="check-button" data-action="toggle" data-id="${task.id}" aria-label="Mark ${escapeHtml(task.title)} ${task.completed ? "open" : "complete"}"></button>
      <p class="task-title">${escapeHtml(task.title)}</p>
      <button class="delete-button" data-action="delete" data-id="${task.id}">Delete</button>
    </article>`).join("");
}

function escapeHtml(value) {
  return value.replace(/[&<>'"]/g, character => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&#39;", '"': "&quot;" })[character]);
}

async function loadTasks() {
  try { state.tasks = await request("/tasks"); render(); }
  catch (error) { elements.list.innerHTML = `<div class="empty-state">Could not load tasks. Is the API running?</div>`; showMessage(error.message); }
}

async function checkHealth() {
  try { await request("/health"); elements.healthPill.className = "health-pill online"; elements.healthText.textContent = "API online"; }
  catch { elements.healthPill.className = "health-pill offline"; elements.healthText.textContent = "API offline"; }
}

elements.form.addEventListener("submit", async event => {
  event.preventDefault();
  const title = elements.input.value.trim();
  if (!title) return;
  showMessage("");
  try { await request("/tasks", { method: "POST", body: JSON.stringify({ title }) }); elements.input.value = ""; await loadTasks(); }
  catch (error) { showMessage(error.message); }
});

elements.list.addEventListener("click", async event => {
  const button = event.target.closest("button[data-action]");
  if (!button) return;
  const task = state.tasks.find(item => item.id === Number(button.dataset.id));
  if (!task) return;
  try {
    if (button.dataset.action === "toggle") await request(`/tasks/${task.id}`, { method: "PUT", body: JSON.stringify({ completed: !task.completed }) });
    if (button.dataset.action === "delete") await request(`/tasks/${task.id}`, { method: "DELETE" });
    await loadTasks();
  } catch (error) { showMessage(error.message); }
});

document.querySelectorAll(".filter").forEach(button => button.addEventListener("click", () => {
  document.querySelectorAll(".filter").forEach(item => item.classList.remove("active"));
  button.classList.add("active"); state.filter = button.dataset.filter; render();
}));

checkHealth();
loadTasks();
