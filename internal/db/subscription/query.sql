-- name: CreateSubscription :one
-- Создание новой подписки. Возвращает созданную запись.
INSERT INTO subscriptions (
    user_id,
    service_name,
    price,
    start_date,
    end_date
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING id, user_id, service_name, price, start_date, end_date, created_at;

-- name: GetSubscription :one
-- Получение одной подписки по её ID (для деталей).
SELECT id, user_id, service_name, price, start_date, end_date, created_at
FROM subscriptions
WHERE id = $1 LIMIT 1;

-- name: ListSubscriptions :many
-- Получение списка всех подписок конкретного пользователя (сортируем от новых к старым).
SELECT id, user_id, service_name, price, start_date, end_date, created_at
FROM subscriptions
WHERE user_id = $1
ORDER BY start_date DESC;

-- name: UpdateSubscription :one
-- Обновление данных подписки (например, изменение цены или даты окончания).
UPDATE subscriptions
SET
    service_name = $2,
    price = $3,
    start_date = $4,
    end_date = $5
WHERE id = $1
RETURNING id, user_id, service_name, price, start_date, end_date, created_at;

-- name: DeleteSubscription :exec
-- Удаление подписки по ID.
DELETE FROM subscriptions
WHERE id = $1;

-- name: GetTotalPeriodCost :one
-- Агрегация: Суммарная стоимость подписок за выбранный период.
-- Логика: Считаем сумму цен подписок, которые "пересекаются" с заданным периодом.
-- Параметр @service_name_req используется для опциональной фильтрации (если пустая строка - берем всё).
SELECT COALESCE(SUM(price), 0)::bigint as total_amount
FROM subscriptions
WHERE
    user_id = @user_id
    AND (@service_name_req::text = '' OR service_name = @service_name_req)
    AND (
        -- Условие пересечения диапазонов времени:
        -- (StartA <= EndB) AND (EndA >= StartB)
        start_date <= @period_end::date
        AND (end_date IS NULL OR end_date >= @period_start::date)
    );
