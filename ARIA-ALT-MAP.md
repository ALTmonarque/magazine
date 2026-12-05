# Где в index.html лежат ALT и ARIA

Номера строк относятся к файлу `index.html`. В самом файле те же места помечены `[ALT]` и `[ARIA]` (Ctrl+F).
Всего: строк с ALT — 23, строк с ARIA — 105.


## Картинки (все `<img>` сайта)

У каждой картинки есть непустой `alt`. Декоративные SVG-банки (`aria-hidden="true"`) скринридер пропускает, чтобы не читать одно и то же дважды.

| Строка | Файл | alt | ARIA на картинке |
|---|---|---|---|
| 684 | `images/logo-bulls.png` | «Логотип AMPER» | — |
| 751 | `images/redbull-classic.jpg` | «Банка Red Bull Energy Drink, 250 мл» | — |
| 760 | `images/redbull-sugarfree.jpg` | «Банка Red Bull Sugarfree, 250 мл» | — |
| 769 | `images/monster-original.jpg` | «Банка Monster Energy Original Green, 500 мл» | — |
| 778 | `images/redbull-classic-pack.jpg` | «Набор Red Bull Energy Drink, 4 × 250 мл» | — |
| 892 | `images/redbull-classic.jpg` | «Банка Red Bull Energy Drink, 250 мл» | — |
| 901 | `images/redbull-classic.jpg` | «Банка Red Bull Energy Drink, 473 мл» | — |
| 910 | `images/monster-original.jpg` | «Банка Monster Energy Original Green, 500 мл» | — |
| 919 | `images/redbull-sugarfree.jpg` | «Банка Red Bull Sugarfree, 250 мл» | — |
| 928 | `images/monster-ultra-white.jpg` | «Банка Monster Energy Ultra, 500 мл» | — |
| 937 | `images/monster-ultra-fiesta.jpg` | «Банка Monster Energy Ultra Fiesta Mango, 500 мл» | — |
| 946 | `images/redbull-red-edition.jpg` | «Банка Red Bull Red Edition, 250 мл» | — |
| 955 | `images/redbull-blue-edition.jpg` | «Банка Red Bull Blue Edition, 355 мл» | — |
| 964 | `images/monster-mango-loco.jpg` | «Банка Juiced Monster Mango Loco, 500 мл» | — |
| 973 | `images/redbull-classic-pack.jpg` | «Набор Red Bull Energy Drink, 4 × 250 мл» | — |
| 982 | `images/redbull-sugarfree-pack.jpg` | «Набор Red Bull Sugarfree, 4 × 250 мл» | — |
| 991 | `images/monster-zero-sugar-pack.jpg` | «Набор Monster Energy, 4 × 500 мл» | — |
| 1121 | `images/about-warehouse.jpg` | «Вид сверху на большой складской комплекс с грузовиками у ворот погрузки» | aria-describedby="about-warehouse-text" |
| 1125 | `images/about-couriers.jpg` | «Мужчина в наушниках с микрофоном и в форменной рубашке команды Red Bull Racing» | aria-describedby="about-couriers-text" |
| 1129 | `images/about-team.jpg` | «Четыре человека в куртках с логотипами Red Bull стоят в ряд и улыбаются» | aria-describedby="about-team-text" |
| 1229 | `images/logo-bulls.png` | «Логотип AMPER» | — |
| 1271 | `images/logo-bulls.png` | «Логотип помощника AMPER» | — |
| 1734 | *генерируется скриптом (функция `photo`)* | «Банка/Набор + название + объём» (функция `productAlt`) | — |

## Все ALT и ARIA по страницам

- **ALT** — текст вместо картинки: его читает скринридер, он виден, если картинка не загрузилась.
- **ARIA** (`aria-*`, `role`) — подсказки для скринридера там, где одного HTML мало.
- Строки `JS` — места, где скрипт создаёт или меняет эти атрибуты уже после загрузки страницы.

### ИКОНКИ (SVG-спрайт)

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 650 | ARIA | `<svg>` | `aria-hidden="true"` |

### ШАПКА САЙТА

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 684 | ALT ARIA | `<a .logo>` | `alt="Логотип AMPER"`<br>`aria-label="AMPER, на главную"` |
| 685 | ARIA | `<nav .nav>` | `aria-label="Основная навигация"` |
| 694 | ARIA | `<button .icon-button>` | `aria-label="Поиск по сайту (клавиша /)"`<br>`aria-hidden="true"` |
| 695 | ARIA | `<button .icon-button>` | `aria-label="Включить светлую тему"`<br>`aria-hidden="true"`<br>`aria-hidden="true"` |
| 697 | ARIA | `<button .icon-button>` | `aria-label="Меню"`<br>`aria-expanded="false"`<br>`aria-controls="nav"`<br>`aria-hidden="true"` |

### СТРАНИЦА 1 · ГЛАВНАЯ

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 710 | ARIA | `<span .hero__mark>` | `aria-hidden="true"` |
| 720 | ARIA | `<li>` | `aria-hidden="true"` |
| 721 | ARIA | `<li>` | `aria-hidden="true"` |
| 722 | ARIA | `<li>` | `aria-hidden="true"` |
| 728 | ARIA | `<section .section>` | `aria-labelledby="level-title"` |
| 743 | ARIA | `<section .section>` | `aria-labelledby="popular-title"` |
| 751 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Energy Drink, 250 мл"`<br>`aria-hidden="true"` |
| 755 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 760 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Sugarfree, 250 мл"`<br>`aria-hidden="true"` |
| 764 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 769 | ALT ARIA | `<div .card__media>` | `alt="Банка Monster Energy Original Green, 500 мл"`<br>`aria-hidden="true"` |
| 773 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 4 из 4"` |
| 778 | ALT ARIA | `<div .card__media>` | `alt="Набор Red Bull Energy Drink, 4 × 250 мл"`<br>`aria-hidden="true"` |
| 782 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 790 | ARIA | `<section .section>` | `aria-labelledby="cat-title"` |
| 794 | ARIA | `<a .category>` | `aria-hidden="true"` |
| 795 | ARIA | `<a .category>` | `aria-hidden="true"` |
| 796 | ARIA | `<a .category>` | `aria-hidden="true"` |
| 797 | ARIA | `<a .category>` | `aria-hidden="true"` |
| 802 | ARIA | `<section .section>` | `aria-labelledby="how-title"` |
| 813 | ARIA | `<section .section>` | `aria-labelledby="rev-title"` |

### СТРАНИЦА 2 · КАТАЛОГ

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 842 | ARIA | `<nav>` | `aria-label="Хлебные крошки"`<br>`aria-current="page"` |
| 848 | ARIA | `<aside .filters>` | `aria-label="Фильтры"` |
| 849 | ARIA | `<button .button>` | `aria-expanded="false"`<br>`aria-controls="filters-body"` |
| 876 | ARIA | `<section>` | `aria-labelledby="catalog-list-title"` |
| 879 | ARIA | `<div .toolbar__search>` | `aria-hidden="true"` |
| 888 | ARIA | `<span .toolbar__count>` | `aria-live="polite"` |
| 892 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Energy Drink, 250 мл"`<br>`aria-hidden="true"` |
| 896 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 901 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Energy Drink, 473 мл"`<br>`aria-hidden="true"` |
| 905 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 3 из 4"` |
| 910 | ALT ARIA | `<div .card__media>` | `alt="Банка Monster Energy Original Green, 500 мл"`<br>`aria-hidden="true"` |
| 914 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 4 из 4"` |
| 919 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Sugarfree, 250 мл"`<br>`aria-hidden="true"` |
| 923 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 928 | ALT ARIA | `<div .card__media>` | `alt="Банка Monster Energy Ultra, 500 мл"`<br>`aria-hidden="true"` |
| 932 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 4 из 4"` |
| 937 | ALT ARIA | `<div .card__media>` | `alt="Банка Monster Energy Ultra Fiesta Mango, 500 мл"`<br>`aria-hidden="true"` |
| 941 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 4 из 4"` |
| 946 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Red Edition, 250 мл"`<br>`aria-hidden="true"` |
| 950 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 955 | ALT ARIA | `<div .card__media>` | `alt="Банка Red Bull Blue Edition, 355 мл"`<br>`aria-hidden="true"` |
| 959 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 2 из 4"` |
| 964 | ALT ARIA | `<div .card__media>` | `alt="Банка Juiced Monster Mango Loco, 500 мл"`<br>`aria-hidden="true"` |
| 968 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 4 из 4"` |
| 973 | ALT ARIA | `<div .card__media>` | `alt="Набор Red Bull Energy Drink, 4 × 250 мл"`<br>`aria-hidden="true"` |
| 977 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 982 | ALT ARIA | `<div .card__media>` | `alt="Набор Red Bull Sugarfree, 4 × 250 мл"`<br>`aria-hidden="true"` |
| 986 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 1 из 4"` |
| 991 | ALT ARIA | `<div .card__media>` | `alt="Набор Monster Energy, 4 × 500 мл"`<br>`aria-hidden="true"` |
| 995 | ARIA | `<div .card__level>` | `role="img"`<br>`aria-label="Уровень заряда 4 из 4"` |

### СТРАНИЦА 3 · КАРТОЧКА НАПИТКА

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 1013 | ARIA | `<nav>` | `aria-label="Хлебные крошки"`<br>`aria-current="page"` |
| 1016 | ARIA | `<section .product>` | `aria-labelledby="p-title"` |
| 1031 | ARIA | `<div .qty>` | `role="group"`<br>`aria-labelledby="qty-label"`<br>`aria-label="Меньше"`<br>`aria-label="Больше"` |
| 1039 | ARIA | `<section .panel>` | `aria-labelledby="inc-title"` |
| 1040 | ARIA | `<section .panel>` | `aria-labelledby="spec-title"` |
| 1043 | ARIA | `<section .order>` | `aria-labelledby="order-title"` |
| 1060 | ARIA | `<section .section>` | `aria-labelledby="sim-title"` |

### СТРАНИЦА 4 · О МАГАЗИНЕ

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 1074 | ARIA | `<nav>` | `aria-label="Хлебные крошки"`<br>`aria-current="page"` |
| 1081 | ARIA | `<section .section>` | `aria-labelledby="pr-title"` |
| 1092 | ARIA | `<section .section>` | `aria-labelledby="nm-title"` |
| 1104 | ARIA | `<section .section>` | `aria-labelledby="tl-title"` |
| 1116 | ARIA | `<section .section>` | `aria-labelledby="gal-title"` |
| 1121 | ALT ARIA | `<div .about-role__visual>` | `alt="Вид сверху на большой складской комплекс с грузовиками у ворот погрузки"`<br>`aria-describedby="about-warehouse-text"` |
| 1125 | ALT ARIA | `<div .about-role__visual>` | `alt="Мужчина в наушниках с микрофоном и в форменной рубашке команды Red Bull Racing"`<br>`aria-describedby="about-couriers-text"` |
| 1129 | ALT ARIA | `<div .about-role__visual>` | `alt="Четыре человека в куртках с логотипами Red Bull стоят в ряд и улыбаются"`<br>`aria-describedby="about-team-text"` |

### СТРАНИЦА 5 · КОНТАКТЫ (и FAQ)

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 1145 | ARIA | `<nav>` | `aria-label="Хлебные крошки"`<br>`aria-current="page"` |
| 1150 | ARIA | `<li>` | `aria-hidden="true"` |
| 1151 | ARIA | `<li>` | `aria-hidden="true"` |
| 1152 | ARIA | `<li>` | `aria-hidden="true"` |
| 1153 | ARIA | `<li>` | `aria-hidden="true"` |
| 1167 | ARIA | `<button .button>` | `aria-hidden="true"` |
| 1182 | ARIA | `<section .section>` | `aria-labelledby="faq-title"` |
| 1187 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-0"`<br>`aria-hidden="true"` |
| 1191 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-1"`<br>`aria-hidden="true"` |
| 1195 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-2"`<br>`aria-hidden="true"` |
| 1199 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-3"`<br>`aria-hidden="true"` |
| 1203 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-4"`<br>`aria-hidden="true"` |
| 1207 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-5"`<br>`aria-hidden="true"` |
| 1211 | ARIA | `<h3>` | `aria-expanded="false"`<br>`aria-controls="faq-6"`<br>`aria-hidden="true"` |

### ПОДВАЛ САЙТА

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 1229 | ALT | `<a .logo>` | `alt="Логотип AMPER"` |
| 1243 | ARIA | `<li>` | `aria-hidden="true"` |
| 1244 | ARIA | `<li>` | `aria-hidden="true"` |
| 1245 | ARIA | `<li>` | `aria-hidden="true"` |
| 1246 | ARIA | `<li>` | `aria-hidden="true"` |
| 1260 | ARIA | `<button .to-top>` | `aria-label="Наверх"`<br>`aria-hidden="true"` |

### ЧАТ-ПОМОЩНИК И ОКНА

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 1268 | ARIA | `<button .chat-fab>` | `aria-label="Открыть чат"`<br>`aria-expanded="false"`<br>`aria-controls="chat"`<br>`aria-hidden="true"` |
| 1269 | ARIA | `<section .chat>` | `aria-label="Чат с помощником"` |
| 1271 | ALT | `<span .chat__avatar>` | `alt="Логотип помощника AMPER"` |
| 1273 | ARIA | `<button .icon-button>` | `aria-label="Закрыть чат"`<br>`aria-hidden="true"` |
| 1275 | ARIA | `<div .chat__log>` | `role="log"` |
| 1280 | ARIA | `<button .chat__send>` | `aria-label="Отправить"`<br>`aria-hidden="true"` |
| 1284 | ARIA | `<dialog .dialog>` | `aria-label="Поиск по сайту"` |
| 1285 | ARIA | `<div .search__bar>` | `aria-hidden="true"`<br>`aria-label="Закрыть поиск"`<br>`aria-hidden="true"` |
| 1289 | ARIA | `<dialog .dialog>` | `aria-labelledby="done-title"` |
| 1291 | ARIA | `<div .dialog__mark>` | `aria-hidden="true"` |

### СКРИПТ: данные напитков (ITEMS), функции, поведение страниц

| Строка | Метка | Элемент | Атрибуты |
|---|---|---|---|
| 1705 | ARIA | `JS` | `aria-hidden="true"` |
| 1707 | ARIA | `JS` | `aria-hidden="true"` |
| 1709 | ARIA | `JS` | `role="img"`<br>`aria-label="Уровень заряда ${LEVEL[i.level].n} из 4"` |
| 1734 | ALT | `JS` | `alt="${productAlt(i)}" (собирается из названия и объёма)` |
| 1915 | ARIA | `JS` | `aria-invalid (меняется скриптом)` |
| 1972 | ARIA | `JS` | — |
