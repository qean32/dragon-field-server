INSERT INTO public.attributes (id, name, formula_name, description, formula) VALUES
    (1,  'Сила',              'str_base',        'Физическая мощь персонажа',           'str_base + level * 1'),
    (2,  'Ловкость',          'dex_base',        'Координация и скорость реакции',      'dex_base + level * 1'),
    (3,  'Телосложение',      'con_base',        'Выносливость и здоровье',             'con_base + level * 1'),
    (4,  'Интеллект',         'int_base',        'Память, логика и знания',             'int_base + level * 1'),
    (5,  'Мудрость',          'wis_base',        'Восприятие и интуиция',               'wis_base + level * 1'),
    (6,  'Харизма',           'cha_base',        'Убеждение и присутствие',             'cha_base + level * 1'),

    (7,  'Здоровье (HP)',     'hp_max',          'Максимальный запас здоровья',         'con_mod * level + class_hp'),
    (8,  'Мана (MP)',         'mp_max',          'Запас магической энергии',            'int_mod * level + class_mp'),
    (9,  'Выносливость (SP)', 'sp_max',          'Запас физической энергии',            'con_mod * level + class_sp'),

    (10, 'Инициатива',        'initiative',      'Порядок хода в бою',                  'dex_mod + level / 2'),
    (11, 'Скорость',          'speed',           'Скорость перемещения (футы)',         'base_speed + dex_mod * 5'),
    (12, 'Класс брони (AC)',  'armor_class',     'Сложность попадания по персонажу',    '10 + dex_mod + armor_bonus'),
    (13, 'Атака',             'attack_bonus',    'Бонус к броску атаки',                'level + str_mod'),

    (14, 'Стойкость',         'saving_fort',     'Сопротивление физическим эффектам',   'con_mod + level / 2'),
    (15, 'Реакция',           'saving_reflex',   'Сопротивление ловкости',              'dex_mod + level / 2'),
    (16, 'Воля',              'saving_will',     'Сопротивление ментальным эффектам',   'wis_mod + level / 2'),
    (17, 'Восприятие',        'passive_perception', 'Пассивное внимание',               '10 + wis_mod + proficiency'),

    (18, 'Урон',              'damage_base',     'Базовый урон оружия',                 'weapon_dice + str_mod'),
    (19, 'Магическая мощь',   'spell_power',     'Бонус к урону заклинаний',            'int_mod + level / 2'),
    (20, 'Исцеление',         'healing_power',   'Сила исцеления',                      'wis_mod + level / 2'),

    (21, 'Скрытность',        'stealth',         'Бонус к скрытным действиям',          'dex_mod + proficiency'),
    (22, 'Взлом',             'lockpicking',     'Бонус к взлому замков',               'dex_mod + proficiency'),
    (23, 'Убеждение',         'persuasion',      'Бонус к социальным проверкам',        'cha_mod + proficiency'),
    (24, 'Анализ',            'investigation',   'Бонус к расследованиям',              'int_mod + proficiency'),

    (25, 'Сопротивление огню',   'fire_res',     'Снижение урона огнём',                'fire_res'),
    (26, 'Сопротивление холоду', 'cold_res',     'Снижение урона холодом',              'cold_res'),
    (27, 'Сопротивление яду',    'poison_res',   'Снижение урона ядом',                 'poison_res'),
    (28, 'Сопротивление магии',  'magic_res',    'Снижение магического урона',          'magic_res'),

    (29, 'Грузоподъёмность',  'carry_capacity',  'Максимальный вес инвентаря',          'str_base * 15'),
    (30, 'Скорость обучения', 'xp_multiplier',   'Множитель получаемого опыта',         '1 + int_mod * 0.05')
ON CONFLICT (id) DO UPDATE SET
    name         = EXCLUDED.name,
    formula_name = EXCLUDED.formula_name,
    description  = EXCLUDED.description,
    formula      = EXCLUDED.formula;

INSERT INTO public.attribute_patterns (id, name) VALUES
    (1, 'Базовый набор характеристик'),
    (2, 'Боевые показатели'),
    (3, 'Ресурсы'),
    (4, 'Защита'),
    (5, 'Навыки и проверки'),
    (6, 'Сопротивления'),
    (7, 'Экономика')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name;

INSERT INTO public.attributepattern_attributes (attribute_pattern_id, attribute_id) VALUES
    (1, 1), (1, 2), (1, 3), (1, 4), (1, 5), (1, 6),
    (2, 10), (2, 11), (2, 12), (2, 13), (2, 18), (2, 19),
    (3, 7), (3, 8), (3, 9), (3, 20),
    (4, 12), (4, 14), (4, 15), (4, 16), (4, 17),
    (5, 17), (5, 21), (5, 22), (5, 23), (5, 24),
    (6, 25), (6, 26), (6, 27), (6, 28),
    (7, 29), (7, 30)
ON CONFLICT (attribute_pattern_id, attribute_id) DO NOTHING;

INSERT INTO public.categories (id, name, attribute_pattern_id) VALUES
    (1, 'Персонаж', 1),
    (2, 'Вид',      1),
    (3, 'Предмет',  7),
    (4, 'Карта',    NULL),
    (5, 'Механика', 5)
ON CONFLICT (id) DO UPDATE SET
    name                 = EXCLUDED.name,
    attribute_pattern_id = EXCLUDED.attribute_pattern_id;

INSERT INTO public.sub_categories (id, name, category_id) VALUES
    (1,  'Игровой персонаж',     1),
    (2,  'NPC',                  1),
    (3,  'Монстр',               1),
    (4,  'Класс',                1),
    (5,  'Раса',                 1),
    (6,  'Предыстория',          1),
    (7,  'Архетип',              1),

    (8,  'Ландшафт',             2),
    (9,  'Интерьер',             2),
    (10, 'Портрет',              2),
    (11, 'Существо',             2),
    (12, 'Символика',            2),
    (13, 'Артефакт',             2),

    (14, 'Оружие',               3),
    (15, 'Броня',                3),
    (16, 'Расходник',            3),
    (17, 'Материал',             3),
    (18, 'Инструмент',           3),
    (19, 'Сокровище',            3),
    (20, 'Квестовый предмет',    3),

    (21, 'Регион',               4),
    (22, 'Город',                4),
    (23, 'Подземелье',           4),
    (24, 'Здание',               4),
    (25, 'Битва',                4),
    (26, 'Мир',                  4),

    (27, 'Правило',              5),
    (28, 'Заклинание',           5),
    (29, 'Способность',          5),
    (30, 'Состояние',            5),
    (31, 'Снаряжение',           5),
    (32, 'Экономика',            5)
ON CONFLICT (id) DO UPDATE SET
    name        = EXCLUDED.name,
    category_id = EXCLUDED.category_id;

INSERT INTO public.tags (id, name) VALUES
    (1,  'обычный'),
    (2,  'необычный'),
    (3,  'редкий'),
    (4,  'эпический'),
    (5,  'легендарный'),
    (6,  'хоумбрю'),
    (7,  'официальный'),
    (8,  'в-работе'),
    (9,  'плейтест'),
    (10, 'нпс'),
    (11, 'босс'),
    (12, 'для-игроков'),
    (13, 'только-для-мастера'),
    (14, 'тёмный'),
    (15, 'юмор'),
    (16, 'гримдарк'),
    (17, 'высокое-фэнтези'),
    (18, 'низкое-фэнтези'),
    (19, 'научная-фантастика'),
    (20, 'хоррор'),
    (21, 'dnd5e'),
    (22, 'pathfinder'),
    (23, 'osr'),
    (24, 'универсальный'),
    (25, 'обменный'),
    (26, 'квестовый'),
    (27, 'крафт'),
    (28, 'лор')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name;

INSERT INTO public.users (id, name, email, bio, role, password_hash) VALUES
    (1, 'Admin',       'admin@dragonfield.local',   'admin',        'admin', '$2a$10$Vwr054xtTUoPZzD.A1zFLeVz80LR.1F44ZLLmE0BZcNP8oePOZRN2'),
    (2, 'Dungeon Master', 'dm@dragonfield.local',  'user',              'user',  '$2a$10$Vwr054xtTUoPZzD.A1zFLeVz80LR.1F44ZLLmE0BZcNP8oePOZRN2'),
    (3, 'Player One',   'player@dragonfield.local', 'user',               'user',  '$2a$10$Vwr054xtTUoPZzD.A1zFLeVz80LR.1F44ZLLmE0BZcNP8oePOZRN2')
ON CONFLICT (id) DO UPDATE SET
    name          = EXCLUDED.name,
    email         = EXCLUDED.email,
    bio           = EXCLUDED.bio,
    role          = EXCLUDED.role,
    password_hash = EXCLUDED.password_hash;

INSERT INTO public.cards (id, category_id, sub_category_id, author_id, attributes, name, subtitle, description, label, gallery) VALUES
    (1, 1, 1, 1, '{"str_base":15,"dex_base":12,"con_base":14,"int_base":10,"wis_base":11,"cha_base":8}', 'Громобой', 'Воин-ветеран', 'Опытный воин с двуручным мечом.', 'воин', '[]'::jsonb),
    (2, 1, 2, 2, '{"str_base":10,"dex_base":14,"con_base":12,"int_base":16,"wis_base":13,"cha_base":15}', 'Эльдрин', 'Маг-советник', 'Мудрый маг, советник короля.', 'маг', '[]'::jsonb),
    (3, 1, 3, 2, '{"str_base":18,"dex_base":10,"con_base":16,"int_base":6,"wis_base":8,"cha_base":6}', 'Тролль-громила', 'Лесной монстр', 'Огромный тролль, обитающий в лесах.', 'монстр', '[]'::jsonb),
    (4, 3, 14, 1, '{}', 'Клинок Зари', 'Оружие', 'Магический меч, светящийся на рассвете.', 'редкий', '[]'::jsonb),
    (5, 4, 22, 3, '{}', 'Порт Свободы', 'Город', 'Крупный торговый порт на побережье.', 'город', '[]'::jsonb)
ON CONFLICT (id) DO UPDATE SET
    category_id     = EXCLUDED.category_id,
    sub_category_id = EXCLUDED.sub_category_id,
    author_id       = EXCLUDED.author_id,
    attributes      = EXCLUDED.attributes,
    name            = EXCLUDED.name,
    subtitle        = EXCLUDED.subtitle,
    description     = EXCLUDED.description,
    label           = EXCLUDED.label,
    gallery         = EXCLUDED.gallery;

INSERT INTO public.card_tags (card_id, tag_id) VALUES
    (1, 1), (1, 12), (1, 21),
    (2, 2), (2, 12), (2, 21),
    (3, 1), (3, 10), (3, 11),
    (4, 3), (4, 21),
    (5, 1), (5, 21)
ON CONFLICT (card_id, tag_id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('public.users',             'id'), (SELECT MAX(id) FROM public.users),             true);
SELECT setval(pg_get_serial_sequence('public.categories',        'id'), (SELECT MAX(id) FROM public.categories),        true);
SELECT setval(pg_get_serial_sequence('public.sub_categories',    'id'), (SELECT MAX(id) FROM public.sub_categories),    true);
SELECT setval(pg_get_serial_sequence('public.tags',              'id'), (SELECT MAX(id) FROM public.tags),              true);
SELECT setval(pg_get_serial_sequence('public.attributes',        'id'), (SELECT MAX(id) FROM public.attributes),        true);
SELECT setval(pg_get_serial_sequence('public.attribute_patterns','id'), (SELECT MAX(id) FROM public.attribute_patterns),true);
SELECT setval(pg_get_serial_sequence('public.cards',             'id'), (SELECT MAX(id) FROM public.cards),             true);
