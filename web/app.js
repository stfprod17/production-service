const products = document.querySelector('#products');
const status = document.querySelector('#status');
const form = document.querySelector('#product-form');
const modal = document.querySelector('#modal');
let offset = 0;
const limit = 12;

function field(product, snake, camel) { return product[snake] ?? product[camel]; }
function query() {
  const params = new URLSearchParams({ limit, offset });
  const fields = { name: 'filter-name', category_id: 'filter-category', min_price: 'filter-min', max_price: 'filter-max', sort: 'filter-sort', order: 'filter-order' };
  for (const [key, id] of Object.entries(fields)) {
    const value = document.getElementById(id)?.value;
    if (value) params.set(key, value);
  }
  return params;
}
function escapeHtml(value) {
  return String(value ?? '').replace(/[&<>'"]/g, char => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;' }[char]));
}
function card(product) {
  const id = field(product, 'id', 'Id');
  const name = field(product, 'name', 'Name') || 'Без названия';
  const category = field(product, 'category_id', 'CategoryID') || 'Товар';
  const description = field(product, 'description', 'Description') || 'Описание пока не добавлено';
  const price = Number(field(product, 'price', 'Price') || 0);
  const currency = { 1: '₽', 2: '$', 3: '€' }[field(product, 'currency_id', 'CurrencyID')] || '₽';
  const rating = field(product, 'rating', 'Rating') || 0;
  const image = field(product, 'image_id', 'ImageID');
  const imageMarkup = image && (image.startsWith('data:image/') || image.startsWith('http')) ? `<img class="product-image" src="${escapeHtml(image)}" alt="${escapeHtml(name)}">` : '';
  return `<article class="product product-link" data-id="${escapeHtml(id)}">${imageMarkup}<p class="eyebrow">${escapeHtml(category)}</p><h3>${escapeHtml(name)}</h3><p>${escapeHtml(description)}</p><strong>${price.toLocaleString('ru-RU')} ${currency}</strong><small>Рейтинг: ${rating}/5</small><div class="product-actions"><button class="ghost edit-product" data-id="${escapeHtml(id)}">Изменить</button><button class="danger delete-product" data-id="${escapeHtml(id)}">Удалить</button></div></article>`;
}

function updateCartCount() {
  const cart = JSON.parse(localStorage.getItem('nexora-cart') || '[]');
  const count = cart.reduce((total, item) => total + item.quantity, 0);
  const element = document.querySelector('#cart-count');
  if (element) element.textContent = count;
}
async function load(reset = false) {
  if (reset) { offset = 0; products.innerHTML = ''; }
  status.textContent = 'Загрузка...';
  try {
    const response = await fetch(`/api/products?${query()}`);
    if (!response.ok) throw new Error('Не удалось загрузить каталог');
    const data = await response.json();
    products.insertAdjacentHTML('beforeend', data.map(card).join(''));
    offset += data.length;
    document.querySelector('#more').hidden = data.length < limit;
    status.textContent = data.length ? '' : (offset ? 'Больше товаров нет' : 'Товаров пока нет');
  } catch (error) { status.textContent = error.message; }
}
async function login(email, password) {
  const response = await fetch('/api/auth/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email, password }) });
  if (!response.ok) throw new Error('Неверный email или пароль');
  localStorage.setItem('token', (await response.json()).token);
}
async function getToken() {
  const token = localStorage.getItem('token');
  if (token) return token;
  document.querySelector('#login-modal').classList.remove('hidden');
  return null;
}
function openProduct(product = null) {
  form.reset();
  document.querySelector('#image-preview').classList.add('hidden');
  form.elements.image_id.value = product ? field(product, 'image_id', 'ImageID') ?? '' : '';
  form.elements.id.value = product ? field(product, 'id', 'Id') : '';
  document.querySelector('#form-title').textContent = product ? 'Изменить товар' : 'Добавить в каталог';
  document.querySelector('#form-submit').textContent = product ? 'Сохранить изменения' : 'Добавить товар';
  if (product) for (const key of ['name', 'description', 'price', 'currency_id', 'category_id', 'specification']) form.elements[key].value = field(product, key, key.replace(/_([a-z])/g, (_, letter) => letter.toUpperCase())) ?? '';
  modal.classList.remove('hidden');
}
form.addEventListener('submit', async event => {
  event.preventDefault();
  try {
    const token = await getToken();
    if (!token) return;
    const data = Object.fromEntries(new FormData(form));
    const id = data.id;
    delete data.id;
    data.price = Number(data.price);
    data.currency_id = Number(data.currency_id);
    const response = await fetch(id ? `/api/products/${encodeURIComponent(id)}` : '/api/products', { method: id ? 'PUT' : 'POST', headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` }, body: JSON.stringify(data) });
    if (!response.ok) throw new Error((await response.json()).error || 'Не удалось сохранить товар');
    modal.classList.add('hidden');
    load(true);
  } catch (error) { document.querySelector('#form-message').textContent = error.message; }
});

document.querySelector('#image-file').addEventListener('change', event => {
  const file = event.target.files[0];
  if (!file) return;
  const message = document.querySelector('#form-message');
  if (file.size > 2 * 1024 * 1024) {
    event.target.value = '';
    message.textContent = 'Фотография должна быть меньше 2 МБ';
    return;
  }
  const reader = new FileReader();
  reader.onload = () => {
    form.elements.image_id.value = reader.result;
    const preview = document.querySelector('#image-preview');
    preview.src = reader.result;
    preview.classList.remove('hidden');
    message.textContent = '';
  };
  reader.readAsDataURL(file);
});
document.querySelector('#login-form').addEventListener('submit', async event => {
  event.preventDefault();
  const data = Object.fromEntries(new FormData(event.currentTarget));
  try { await login(data.email, data.password); document.querySelector('#login-modal').classList.add('hidden'); document.querySelector('#open-login').textContent = 'Администратор'; }
  catch (error) { document.querySelector('#login-message').textContent = error.message; }
});
products.addEventListener('click', async event => {
  const button = event.target.closest('button');
  const productElement = event.target.closest('.product-link');
  if (!button && productElement) window.location.href = `/product.html?id=${encodeURIComponent(productElement.dataset.id)}`;
  if (!button) return;
  const response = await fetch(`/api/products/${encodeURIComponent(button.dataset.id)}`);
  if (!response.ok) return;
  const product = await response.json();
  if (button.classList.contains('edit-product')) openProduct(product);
  if (button.classList.contains('delete-product') && confirm('Удалить этот товар?')) {
    const token = await getToken();
    if (!token) return;
    await fetch(`/api/products/${encodeURIComponent(button.dataset.id)}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token}` } });
    load(true);
  }
});
document.querySelector('#open-create').onclick = () => openProduct();
document.querySelector('#open-login').onclick = () => document.querySelector('#login-modal').classList.remove('hidden');
document.querySelector('#close-create').onclick = () => modal.classList.add('hidden');
document.querySelector('#close-login').onclick = () => document.querySelector('#login-modal').classList.add('hidden');
modal.onclick = event => { if (event.target === modal) modal.classList.add('hidden'); };
document.querySelector('#login-modal').onclick = event => { if (event.target === event.currentTarget) event.currentTarget.classList.add('hidden'); };
document.querySelector('#refresh').onclick = () => load(true);
document.querySelector('#more').onclick = () => load();
for (const id of ['filter-name', 'filter-category', 'filter-min', 'filter-max', 'filter-sort', 'filter-order']) document.getElementById(id).addEventListener('change', () => load(true));
load(true);
updateCartCount();
