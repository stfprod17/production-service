const itemsElement = document.querySelector('#cart-items');
const emptyElement = document.querySelector('#cart-empty');
const summary = document.querySelector('#cart-summary');
const totalElement = document.querySelector('#cart-total');
const currency = { 1: '₽', 2: '$', 3: '€' };
const field = (product, snake, camel) => product[snake] ?? product[camel];
const escapeHtml = value => String(value ?? '').replace(/[&<>'"]/g, char => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;' }[char]));
function getCart() { return JSON.parse(localStorage.getItem('nexora-cart') || '[]'); }
function saveCart(cart) { localStorage.setItem('nexora-cart', JSON.stringify(cart)); render(); }
function render() {
  const cart = getCart();
  emptyElement.classList.toggle('hidden', cart.length !== 0);
  summary.classList.toggle('hidden', cart.length === 0);
  itemsElement.innerHTML = cart.map((item, index) => {
    const product = item.product;
    const name = field(product, 'name', 'Name') || 'Без названия';
    const price = Number(field(product, 'price', 'Price') || 0);
    const symbol = currency[field(product, 'currency_id', 'CurrencyID')] || '₽';
    return `<article class="cart-item"><div><h3>${escapeHtml(name)}</h3><small>${price.toLocaleString('ru-RU')} ${symbol} за единицу</small></div><input class="cart-quantity" data-index="${index}" type="number" min="1" value="${item.quantity}"><strong>${(price * item.quantity).toLocaleString('ru-RU')} ${symbol}</strong><button class="danger remove-item" data-index="${index}">Удалить</button></article>`;
  }).join('');
  const total = cart.reduce((sum, item) => sum + Number(field(item.product, 'price', 'Price') || 0) * item.quantity, 0);
  totalElement.textContent = `${total.toLocaleString('ru-RU')} ₽`;
}
itemsElement.addEventListener('change', event => {
  if (!event.target.classList.contains('cart-quantity')) return;
  const cart = getCart();
  cart[Number(event.target.dataset.index)].quantity = Math.max(1, Number(event.target.value) || 1);
  saveCart(cart);
});
itemsElement.addEventListener('click', event => {
  if (!event.target.classList.contains('remove-item')) return;
  const cart = getCart();
  cart.splice(Number(event.target.dataset.index), 1);
  saveCart(cart);
});
document.querySelector('#checkout').onclick = () => alert('Оформление заказа будет добавлено следующим этапом.');
render();
