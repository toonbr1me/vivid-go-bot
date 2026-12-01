#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
  echo "Использование: make theme-new NAME=mybrand" >&2
  exit 2
fi

name=$1
case "$name" in
  *[!a-z0-9_-]*)
    echo "NAME может содержать только строчные латинские буквы, цифры, дефис и подчёркивание." >&2
    exit 2
    ;;
esac

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
source_dir="$root/web/themes/starter"
target_dir="$root/web/themes/$name"

if [ ! -d "$source_dir" ]; then
  echo "Не найдена исходная тема: $source_dir" >&2
  exit 1
fi
if [ -e "$target_dir" ]; then
  echo "Тема уже существует: web/themes/$name" >&2
  exit 1
fi

cleanup() {
  status=$?
  if [ "$status" -ne 0 ] && [ -d "$target_dir" ]; then
    rm -rf -- "$target_dir"
  fi
  exit "$status"
}
trap cleanup EXIT

cp -R "$source_dir" "$target_dir"
if [ -f "$target_dir/theme.json" ]; then
  sed -i "s/\"brand\"[[:space:]]*:[[:space:]]*\"[^\"]*\"/\"brand\": \"$name\"/" "$target_dir/theme.json"
fi

trap - EXIT
printf 'Создана тема: web/themes/%s\n' "$name"
printf '\nСледующие шаги:\n'
printf '  1. Настройте web/themes/%s/theme.json и static/brand.css.\n' "$name"
printf '  2. Запустите превью: make theme-preview NAME=%s PORT=8080\n' "$name"
printf '     (нужна VIVID_LAB_DATABASE_URL для изолированной локальной БД).\n'
printf '  3. Для рабочего сайта задайте WEB_DIR=web/themes/%s и перезапустите приложение.\n' "$name"
printf '     В Docker смонтируйте каталог темы и укажите путь внутри контейнера.\n'
