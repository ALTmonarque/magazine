"use strict";

/* ==========================================================================
   AMPER — учебные функции интернет-магазина (контрольная работа №4)
   Подключён в <head> через defer, поэтому выполняется после разбора страницы.
   Результаты работы выводятся в консоль браузера (F12 → Console).
   ========================================================================== */


/* ---------- 1. Объект товара: строки, числа, логические значения, объект ---------- */

const demoProduct = {
  id: "redbull-250",            // строка
  name: "Red Bull Energy Drink", // строка
  brand: "Red Bull",            // строка
  price: 159,                   // число (₽)
  volumeMl: 250,                // число
  caffeineMg: 80,               // число
  discountPercent: 10,          // число (скидка в процентах)
  stock: 24,                    // число (остаток на складе)
  inStock: true,                // логическое значение
  isNew: false,                 // логическое значение
  nutrition: {                  // вложенный объект
    sugarG: 11,
    kcal: 46
  }
};


/* ---------- 2. Функции ---------- */

/* Форматирование цены: 1299 → «1 299 ₽» */
function formatPrice(value) {
  if (typeof value !== "number" || !Number.isFinite(value)) {
    return "цена не указана";
  }
  return value.toLocaleString("ru-RU", { maximumFractionDigits: 2 }) + " ₽";
}

/* Расчёт скидки: возвращает объект с суммой скидки и итоговой ценой.
   Если данные некорректны, возвращает null. */
function calcDiscount(price, percent) {
  const isPriceValid = typeof price === "number" && price > 0;
  const isPercentValid = typeof percent === "number" && percent >= 0 && percent <= 100;
  if (!isPriceValid || !isPercentValid) {
    return null;
  }
  const saved = Math.round((price * percent) / 100);
  return { oldPrice: price, percent, saved, finalPrice: price - saved };
}

/* Статус товара по наличию, остатку, скидке и признаку новинки */
function getProductStatus(product) {
  const available = product.inStock && product.stock > 0;
  if (!available) return "Нет в наличии";
  if (product.stock <= 5) return "Заканчивается";
  if (product.isNew) return "Новинка";
  if (product.discountPercent > 0) return "Скидка";
  return "В наличии";
}

/* Краткое описание товара одной строкой */
function getShortDescription(product) {
  const discount = calcDiscount(product.price, product.discountPercent);
  const hasDiscount = discount !== null && discount.saved > 0;
  const priceText = hasDiscount
    ? `${formatPrice(discount.finalPrice)} (было ${formatPrice(product.price)})`
    : formatPrice(product.price);
  return `${product.name}, ${product.volumeMl} мл, ${product.caffeineMg} мг кофеина — ${priceText}. ${getProductStatus(product)}.`;
}

/* Стоимость заказа: цена × количество (+ подарочная упаковка, если нужна) */
function calcOrderTotal(price, quantity, giftWrap = false) {
  const wrapPrice = giftWrap ? 90 : 0;
  return (price + wrapPrice) * quantity;
}


/* ---------- 3. Вывод результатов в консоль ---------- */

/* Арифметические операторы, операторы сравнения и логические операторы */
function logOperators(product) {
  const qty = 3;
  const cansInPack = 6;
  const totalCans = 14;

  console.group("Операторы");

  console.log("Арифметические операторы:");
  console.table({
    "цена × количество (*)": product.price * qty,
    "цена + подарочная упаковка (+)": product.price + 90,
    "цена − скидка (−)": product.price - calcDiscount(product.price, product.discountPercent).saved,
    "кофеин на 100 мл (/)": (product.caffeineMg / product.volumeMl) * 100,
    "полных упаковок по 6 шт. в 14 банках (Math.floor)": Math.floor(totalCans / cansInPack),
    "банок сверх упаковок (%)": totalCans % cansInPack,
    "объём трёх банок в литрах (/)": (product.volumeMl * qty) / 1000,
    "2 в степени 3 (**)": 2 ** 3
  });

  console.log("Операторы сравнения:");
  console.table({
    "цена > 100": product.price > 100,
    "остаток <= 5": product.stock <= 5,
    "кофеин >= 80": product.caffeineMg >= 80,
    "бренд === 'Red Bull'": product.brand === "Red Bull",
    "бренд !== 'Monster'": product.brand !== "Monster",
    "цена == '159' (нестрогое)": product.price == "159",
    "цена === '159' (строгое)": product.price === "159"
  });

  console.log("Логические операторы:");
  console.table({
    "inStock && stock > 0 (И)": product.inStock && product.stock > 0,
    "isNew || discountPercent > 0 (ИЛИ)": product.isNew || product.discountPercent > 0,
    "!isNew (НЕ)": !product.isNew,
    "price < 200 && !isNew": product.price < 200 && !product.isNew
  });

  console.groupEnd();
}

/* Результаты функций для демонстрационного товара и его вариантов */
function logFunctions() {
  console.group("Функции");

  console.log("formatPrice:", formatPrice(159), "|", formatPrice(1299), "|", formatPrice(649.5), "|", formatPrice("abc"));
  console.log("calcDiscount(159, 10):", calcDiscount(159, 10));
  console.log("calcDiscount(159, 150) — некорректный процент:", calcDiscount(159, 150));
  console.log("calcOrderTotal(159, 3, true):", formatPrice(calcOrderTotal(159, 3, true)));

  /* Три варианта одного товара, чтобы увидеть все ветки getProductStatus */
  const variants = [
    demoProduct,
    { ...demoProduct, stock: 3 },
    { ...demoProduct, stock: 0, inStock: false },
    { ...demoProduct, discountPercent: 0, isNew: true }
  ];
  variants.forEach((product) => {
    console.log(`Остаток ${product.stock}, inStock=${product.inStock}, isNew=${product.isNew} →`, getProductStatus(product));
  });
  console.log("getShortDescription:", getShortDescription(demoProduct));

  console.groupEnd();
}

/* Те же функции для всего каталога сайта (массив ITEMS из страницы) */
function logCatalog(discountPercent = 10) {
  if (typeof ITEMS === "undefined") return;
  console.group(`Каталог: цены и скидка ${discountPercent}%`);
  console.table(
    ITEMS.map((item) => {
      const discount = calcDiscount(item.price, discountPercent);
      return {
        Название: item.name,
        Объём: `${item.ml} мл`,
        Цена: formatPrice(item.price),
        "Цена со скидкой": formatPrice(discount.finalPrice),
        Экономия: formatPrice(discount.saved)
      };
    })
  );
  console.groupEnd();
}

function runShopDemo() {
  console.group("AMPER: КР №4 — JavaScript");
  console.log("Объект товара:", demoProduct);
  console.log("Типы значений:", {
    name: typeof demoProduct.name,
    price: typeof demoProduct.price,
    inStock: typeof demoProduct.inStock,
    nutrition: typeof demoProduct.nutrition
  });
  logOperators(demoProduct);
  logFunctions();
  logCatalog();
  console.groupEnd();
}

runShopDemo();
