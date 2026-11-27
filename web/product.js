const detail = document.querySelector('#product-detail');
const status = document.querySelector('#product-status');
const escapeHtml = value => String(value ?? '').replace(/[&<>'"]/g, char => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;' }[char]));
const field = (product, snake, camel) => product[snake] ?? product[camel];
const currency = { 1: '₽', 2: '$', 3: '€' };
function updateCartCount() { const cart = JSON.parse(localStorage.getItem('nexora-cart') || '[]'); document.querySelector('#cart-count').textContent = cart.reduce((sum, item) => sum + item.quantity, 0); }
function getCart() { return JSON.parse(localStorage.getItem('nexora-cart') || '[]'); }
function saveCart(cart) { localStorage.setItem('nexora-cart', JSON.stringify(cart)); updateCartCount(); }
async function loadProduct() {
  const id = new URLSearchParams(location.search).get('id');
  if (!id) { status.textContent = 'Товар не найден'; return; }
  try {
    const response = await fetch(`/api/products/${encodeURIComponent(id)}`);
    if (!response.ok) throw new Error('Товар не найден');
    const product = await response.json();
    const name = field(product, 'name', 'Name') || 'Без названия';
    const image = field(product, 'image_id', 'ImageID');
    const imageMarkup = image && (image.startsWith('data:image/') || image.startsWith('http')) ? `<img class="detail-image" src="${escapeHtml(image)}" alt="${escapeHtml(name)}">` : '<div class="detail-placeholder">N</div>';
    const symbol = currency[field(product, 'currency_id', 'CurrencyID')] || '₽';
    detail.innerHTML = `${imageMarkup}<div class="detail-info"><p class="eyebrow">${escapeHtml(field(product, 'category_id', 'CategoryID') || 'Товар')}</p><h1>${escapeHtml(name)}</h1><p class="detail-description">${escapeHtml(field(product, 'description', 'Description') || 'Описание пока не добавлено')}</p><p class="specification">${escapeHtml(field(product, 'specification', 'Specification') || 'Характеристики не указаны')}</p><strong class="detail-price">${Number(field(product, 'price', 'Price') || 0).toLocaleString('ru-RU')} ${symbol}</strong><div class="buy-row"><label>Количество<input id="quantity" type="number" min="1" value="1"></label><button class="primary" id="add-to-cart">Добавить в корзину</button></div><p id="cart-message" class="form-message"></p></div>`;
    detail.classList.remove('hidden');
    status.textContent = '';
    document.querySelector('#add-to-cart').onclick = () => {
      const quantity = Math.max(1, Number(document.querySelector('#quantity').value) || 1);
      const cart = getCart();
      const existing = cart.find(item => item.id === field(product, 'id', 'Id'));
      if (existing) existing.quantity += quantity;
      else cart.push({ id: field(product, 'id', 'Id'), product, quantity });
      saveCart(cart);
      document.querySelector('#cart-message').textContent = 'Товар добавлен в корзину';
    };
  } catch (error) { status.textContent = error.message; }
}
updateCartCount();
loadProduct();
