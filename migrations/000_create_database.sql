-- Миграция 000: Инициализация базы данных
--
-- Примечание: CREATE DATABASE не может быть выполнен внутри транзакции
-- База данных должна быть создана ДО выполнения миграций
--
-- Для Docker Compose: база создается автоматически через POSTGRES_DB=subscriptions
--
-- Для ручного создания базы данных выполните:
-- psql -U postgres -c "CREATE DATABASE subscriptions;"
--
-- Проверка: убеждаемся, что мы работаем в правильной базе данных
DO $$
BEGIN
    IF current_database() != 'subscriptions' THEN
        RAISE EXCEPTION 'Эта миграция должна выполняться в базе данных subscriptions. Текущая БД: %', current_database();
    END IF;
END
$$;

-- Вывод информации о версии PostgreSQL
DO $$
BEGIN
    RAISE NOTICE 'Миграция 000: База данных subscriptions инициализирована';
    RAISE NOTICE 'Версия PostgreSQL: %', version();
END
$$;

