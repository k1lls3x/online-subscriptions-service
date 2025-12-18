-- Подключаем расширение для генерации UUID (если используется версия PG < 13, для 13+ gen_random_uuid() встроен)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE subscriptions (
    -- Уникальный идентификатор подписки. Использование UUID — хорошая практика для микросервисов.
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- ID пользователя. UUID, как указано в требованиях.
    -- Внешний ключ не нужен, так как управление пользователями вне зоны ответственности (см. Примечание 1).
    user_id UUID NOT NULL,

    -- Название сервиса (например, "Yandex Plus").
    service_name VARCHAR(255) NOT NULL,

    -- Стоимость в рублях. Используем INTEGER, так как копейки не нужны (см. Примечание 2).
    -- Добавляем проверку, что цена не отрицательная.
    price INTEGER NOT NULL CHECK (price >= 0),

    -- Дата начала подписки. В коде "07-2025" приводим к "2025-07-01".
    start_date DATE NOT NULL,

    -- Дата окончания подписки. Может быть NULL, если подписка активна бесконечно.
    end_date DATE,

    -- Техническое поле: время создания записи (полезно для отладки и аудита).
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Индекс для быстрого поиска всех подписок конкретного пользователя (Требование 2).
CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);

-- Составной индекс для фильтрации по пользователю и сервису одновременно (Требование 2).
CREATE INDEX idx_subscriptions_user_service ON subscriptions(user_id, service_name);

-- Комментарии к колонкам (опционально, но полезно для документации)
COMMENT ON COLUMN subscriptions.start_date IS 'Дата начала подписки (первое число месяца)';
COMMENT ON COLUMN subscriptions.price IS 'Стоимость подписки в рублях (целое число)';
