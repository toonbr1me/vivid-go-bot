# Установка за 15 минут

Сценарий рассчитан на отдельный инстанс в `/opt/vivid`: приложение и PostgreSQL запускаются через Docker Compose, сайт слушает только `127.0.0.1:8080`. Реверс-прокси и TLS настраиваются вручную.

## Требования

- Linux VPS с правами `root` или `sudo`.
- Docker Engine с плагином Docker Compose.
- Команды `curl`, `tar`, `openssl`, `gzip`; свободный порт `127.0.0.1:8080`.
- Telegram-бот и доступ к API панели Remnawave.

Установка не меняет другие Docker-проекты и не трогает remnawave subpage. Внешний порт приложению не пробрасывается.

## Одна команда

```bash
curl -fsSL https://raw.githubusercontent.com/toonbr1me/vivid-go-bot/main/install.sh | bash
```

Скрипт скачивает архив `main`, записывает настройки в `/opt/vivid/app.env` и `/opt/vivid/db.env`, создаёт пароль PostgreSQL, собирает образ и до двух минут ждёт ответ `http://127.0.0.1:8080/healthz`. CLI сохраняется как `/usr/local/bin/vivid`.

Мастер спросит:

- бренд, `BOT_TOKEN` и Telegram ID администратора;
- домен сайта — можно оставить пустым и заполнить `PUBLIC_BASE_URL` и `SITE_BASE_URL` позже;
- платёжные провайдеры через запятую: `platega`, `yookassa`, `wata`, `stars` или `нет`; для выбранных сервисов будут запрошены их ключи;
- API base URL и токен Remnawave;
- по желанию — контакт поддержки и сроки триала в боте и на сайте.

Остальные параметры получают рабочие значения по умолчанию. Секреты не выводятся в терминал; файлы окружения доступны только root. После ручного изменения `/opt/vivid/app.env` выполните `vivid restart`.

## Реверс-прокси

Установщик **не настраивает** nginx, Caddy, certbot и не выпускает сертификаты. Для публичного сайта и платёжных webhook нужен HTTPS.

Пример server-блока nginx:

```nginx
server {
    listen 80;
    server_name vpn.example.com;
    client_max_body_size 20m;

    # /webhooks/yookassa, /webhooks/platega, /webhooks/wata,
    # /webhooks/remnawave и другие webhook-пути.
    location /webhooks/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Замените `vpn.example.com` на свой домен и самостоятельно добавьте TLS. Этот блок также подходит как основа для HTTPS-конфигурации после получения сертификата.

Caddy — необязательная альтернатива. Простой `Caddyfile`:

```caddy
vpn.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Caddy может сам управлять HTTPS, но установщик этим не управляет. Укажите тот же публичный адрес в `PUBLIC_BASE_URL` и `SITE_BASE_URL`, затем выполните `vivid restart`.

## Управление

```bash
vivid status        # контейнеры и healthz
vivid logs app      # логи приложения; также доступен сервис db
vivid restart       # применить env/compose и перезапустить
vivid doctor        # диагностика внутри app-контейнера
vivid backup        # бэкап PostgreSQL
vivid update        # обновление из main
vivid version       # версия и дата установленных исходников
```

На старом образе без встроенной команды `doctor` CLI покажет подсказку и предложит обновиться.

## Обновления

`vivid update` скачивает свежий архив `main` в `/opt/vivid/updates/<метка времени>` и сравнивает его с `/opt/vivid/src`.

Обычное обновление требует одного короткого подтверждения. Затем CLI автоматически создаёт бэкап, собирает образ с новым тегом, выполняет `up -d` и ждёт `healthz`. Если сборка, запуск или проверка не удались, предыдущие исходники, compose и образ возвращаются автоматически.

**Глобальное обновление** означает, что обнаружено хотя бы одно из следующих изменений:

- появились новые файлы в `internal/storage/migrations/`;
- изменился каталог `deploy/` или `install.sh`;
- добавился, удалился или изменился файл `CHANGELOG*` / `BREAKING*`.

CLI печатает список таких изменений, требует отдельного подтверждения и предлагает заранее сделать бэкап. Это сигнал сначала прочитать заметки к изменениям: обновление может затрагивать схему БД или способ развёртывания.

## Бэкапы

Команда `vivid backup` создаёт проверенный `pg_dump` в `/opt/vivid/backups/vivid-YYYYmmdd-HHMMSS.sql.gz`. Пустые и повреждённые архивы отбрасываются. Файлы старше 14 дней удаляются при создании следующего бэкапа. Перед каждым реально выполняемым обновлением бэкап создаётся автоматически.

Храните копии важных дампов вне сервера: ротация не заменяет внешнее резервное копирование.

## Удаление

Остановить инстанс, сохранив том базы и файлы:

```bash
cd /opt/vivid
docker compose -f compose.yml down
```

Полностью удалить приложение, базу, бэкапы и CLI:

```bash
cd /opt/vivid
docker compose -f compose.yml down -v
sudo rm -rf /opt/vivid
sudo rm -f /usr/local/bin/vivid
```

Последняя команда `down -v` необратимо удаляет том PostgreSQL. Сначала сделайте `vivid backup` и скопируйте дамп на другое устройство.
