# logcli

CLI-утилита для просмотра и фильтрации JSON-логов в терминале.

## Установка

```bash
go build -o logcli ./cmd/logcli
```

## Использование

```bash
kubectl logs my-pod | ./logcli
kubectl logs -f my-pod | ./logcli
cat app.log | ./logcli
```

### Флаги MVP

- `--filter key=value` - фильтр по одному ключу (`dot notation` поддерживается)
- `--fields a,b,c` - вывод только выбранных полей в заданном порядке
- `--pretty` - форматированный JSON (2 пробела)
- `--color` - включить ANSI-цвета
- `--no-color` - выключить ANSI-цвета (по умолчанию)

### Примеры

```bash
kubectl logs my-pod | ./logcli --filter level=ERROR
kubectl logs my-pod | ./logcli --fields timestamp,context.userId,message
kubectl logs my-pod | ./logcli --pretty
kubectl logs my-pod | ./logcli --color
```
