# Infrastructure (Ansible)

Папка содержит Ansible playbooks и роли для подготовки серверов, деплоя стека PulseCRM (Traefik + HTTPS Let's Encrypt + Go API + React + Postgres + Redis + Kafka + MinIO) и регулярного резервного копирования PostgreSQL.

## Структура

- `ansible/inventories/staging` и `production` - хосты, переменные окружения и пример зашифрованного `vault.yml.example`
- `ansible/playbooks/bootstrap.yml` - базовая настройка Linux (UFW, fail2ban, sysctl, Docker Engine + Compose plugin)
- `ansible/playbooks/deploy.yml` - генерация `.env` (включая YooKassa и SMTP), Traefik TLS конфига и выкатка контейнеров с проверкой `/readyz`
- `ansible/playbooks/backup.yml` - ежедневный `pg_dump` в `/var/backups/crm-postgres` с ротацией
- `ansible/playbooks/site.yml` - полный прогон всех трех плейбуков подряд

## Быстрый старт

```bash
cd infrastructure/ansible

# 1. Установить коллекции Ansible
ansible-galaxy collection install -r requirements.yml

# 2. Создать и зашифровать секреты
cp inventories/production/group_vars/vault.yml.example inventories/production/group_vars/vault.yml
ansible-vault encrypt inventories/production/group_vars/vault.yml

# 3. Подготовить сервер и выкатить CRM
ansible-playbook -i inventories/production/hosts.ini playbooks/site.yml --ask-vault-pass

# Только обновить релиз (например, с конкретным Docker-тегом)
ansible-playbook -i inventories/production/hosts.ini playbooks/deploy.yml \
  -e crm_image_tag=sha-1234567 --ask-vault-pass
```
