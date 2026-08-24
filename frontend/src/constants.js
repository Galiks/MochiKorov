export const ICONS = {
  "Пшеница": "🌾",
  "Ранчо": "🐄",
  "Пекарня": "🍞",
  "Кафе": "☕",
  "Магазин": "🏪",
  "Лес": "🌲",
  "Ресторан": "🍣",
  "Фабрика": "🏭",
  "Фрукты": "🍎",
  "Шахта": "⛏️",
  "Крупное предприятие": "🏢",
  "Яблоня": "🍏",
  "Бухта": "⚓",
  "Цветок": "🌸",
  "Лодка": "⛵",
  "Суши": "🍙",
  "Пицца": "🍕",
  "Гамбургер": "🍔",
  "Издатель": "📰",
  "Чемодан": "🧳",
}

export const EFFECT_NAMES = {
  0: "",
  1: "с каждого",
  2: "из банка",
  3: "с активного",
  4: "кража",
  5: "×ранчо",
  6: "×шестерня",
  7: "×пшеница",
  9: "обмен",
}

export const CARD_COLORS = {
  "Blue": "blue",
  "Green": "green",
  "Red": "red",
  "Purple": "purple",
}

// Cards that must not be disabled (starting cards / free landmark).
export const PROTECTED_CARDS = {
  wheat_field: true,
  bakery: true,
  city_hall: true,
}

// Maps a source card to cards that depend on it. Disabling a source
// card also disables its dependents (e.g. vineyard -> winery).
export const CARD_DEPENDENCIES = {
  vineyard: ["winery", "fruit_veg_market"],
  ranch: ["cheese_factory"],
  forest: ["furniture_factory"],
  mine: ["furniture_factory"],
  wheat_field: ["fruit_veg_market"],
  apple_orchard: ["fruit_veg_market"],
  corn_field: ["fruit_veg_market"],
  cafe: ["food_warehouse", "soda_bottling_plant"],
  family_restaurant: ["food_warehouse", "soda_bottling_plant"],
  sushi_bar: ["food_warehouse", "soda_bottling_plant"],
  pizza_joint: ["food_warehouse", "soda_bottling_plant"],
  hamburger_stand: ["food_warehouse", "soda_bottling_plant"],
  french_restaurant: ["food_warehouse", "soda_bottling_plant"],
  harbor_lm: ["tuna_boat"],
}

// Expands a disabled set with all dependents of disabled cards.
export function expandDisabled(disabled) {
  const set = new Set(disabled)
  let changed = true
  while (changed) {
    changed = false
    for (const [src, deps] of Object.entries(CARD_DEPENDENCIES)) {
      if (set.has(src)) {
        for (const d of deps) {
          if (!set.has(d) && !PROTECTED_CARDS[d]) {
            set.add(d)
            changed = true
          }
        }
      }
    }
  }
  return Array.from(set)
}

export const CARD_DESCRIPTIONS = {
  wheat_field: "Даёт 1 монету из банка при броске 1",
  ranch: "Даёт 1 монету из банка при броске 2",
  forest: "Даёт 1 монету из банка при броске 5",
  mine: "Даёт 5 монет из банка при броске 9",
  apple_orchard: "Даёт 3 монеты из банка при броске 10",
  bakery: "Даёт 1 монету из банка при бросках 2 или 3",
  convenience_store: "Даёт 3 монеты из банка при броске 4",
  cheese_factory: "При броске 7 даёт 3 монеты за каждое ваше ранчо",
  furniture_factory: "При броске 8 даёт 3 монеты за каждый ваш лес или шахту",
  fruit_veg_market: "При бросках 11 или 12 даёт 2 монеты за каждое ваше пшеничное поле или яблоневый сад",
  cafe: "При броске 3 берёт 1 монету у активного игрока",
  family_restaurant: "При бросках 9 или 10 берёт 2 монеты у активного игрока",
  stadium: "При броске 6 берёт по 2 монеты у каждого другого игрока",
  tv_station: "При броске 6 крадёт 5 монет у одного другого игрока",
  business_center: "При броске 6 позволяет обменяться одним предприятием с другим игроком",
  train_station: "Позволяет бросать до двух кубиков",
  shopping_mall: "Даёт +1 монету к доходу от ваших магазина и кафе",
  amusement_park: "При любом дубле вы получаете дополнительный ход",
  radio_tower: "Разрешает один переброс кубиков в ваш ход",
  harbor_lm: "Дополнительная достопримечательность (расширение «Бухта»)",
  flower_garden: "Даёт 1 монету из банка при броске 4",
  mackerel_boat: "Даёт 3 монеты из банка при броске 8",
  flower_shop: "Даёт 1 монету из банка при броске 6",
  sushi_bar: "При броске 1 берёт 3 монеты у активного игрока",
  pizza_joint: "При броске 7 берёт 1 монету у активного игрока",
  hamburger_stand: "При броске 8 берёт 1 монету у активного игрока",
  publisher: "При броске 7 берёт по 1 монете у каждого другого игрока",
  airport: "Дополнительная достопримечательность (расширение «Бухта»)",
  tuna_boat: "При броске 12–14 даёт 2 монеты из банка за каждое ваше судно",
  food_warehouse: "При броске 12–13 даёт 2 монеты из банка за каждый ваш ресторан",
  tax_office: "При броске 8–9 забирает половину монет у игроков с 10+ монетами",
  city_hall: "Даётся каждому в начале игры: если у вас 0 монет перед покупкой — получите 1 из банка",
  corn_field: "Даёт 1 монету из банка при броске 3–4",
  vineyard: "Даёт 3 монеты из банка при броске 7",
  general_store: "Даёт 2 монеты из банка при броске 2",
  winery: "При броске 9 даёт 6 монет за каждый ваш виноградник",
  soda_bottling_plant: "При броске 11 даёт 1 монету за каждый ресторан у всех игроков",
  loan_office: "При броске 5–6 платит 2 монеты в банк",
  french_restaurant: "При броске 5 берёт 5 монет у активного игрока",
  park: "При броске 11–13 делит все монеты поровну между игроками",
  members_club: "При броске 12–14 забирает все монеты активного игрока с 3+ достопримечательностями",
  moving_company: "При броске 9–10 вы должны отдать не-фиолетовое предприятие другому игроку и получить 4 монеты",
  demolition_company: "При броске 4 вы должны снести одну достопримечательность и получить 8 монет",
  renovation_company: "При броске 8 закройте тип предприятий на реновацию и получите 1 монету с каждого за каждое здание",
  tech_startup: "При броске 10 получает сумму ваших инвестиций с каждого игрока. В конце хода можете вложить 1 монету",
  international_exhibit_hall: "При броске 10 активирует другое предприятие вместо себя и возвращается на рынок",
}
