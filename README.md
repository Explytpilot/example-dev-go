## Требования

- Go 1.25+
- Поддерживаемые ОС: Linux, macOS, Windows

## Скрипты

### 1. Старт сервера

Автоматически собирает и стартует Shiori сервер на чистой системе

**Linux/macOS:**
```bash
./start-server.sh
```

**Windows:**
```powershell
.\start-server.ps1
```

**Переменные окружения:**
- `SHIORI_PORT` - Порт (по-умолчанию: 8080)

**Примеры:**

*Linux/macOS:*
```bash
# Запуск на порту по-умолчанию 8080
./start-server.sh

# Запуск на кастомном порте 3000
SHIORI_PORT=3000 ./start-server.sh
```

*Windows:*
```powershell
# Запуск на порту по-умолчанию 8080
.\start-server.ps1

# Запуск на кастомном порте 3000
.\start-server.ps1 -Port 3000
# или
$env:SHIORI_PORT=3000; .\start-server.ps1
```

### 2. Запуск тестов

Запускает тесты всего приложения

**Linux/macOS:**
```bash
./run-tests.sh
```

**Windows:**
```powershell
.\run-tests.ps1
```

## Быстрый старт

1. **Склонируйте репозиторий:**
   ```bash
   git clone <repository>
   cd shiori
   ```

2. **Запустите тесты:**
   
   *Linux/macOS:*
   ```bash
   ./run-tests.sh
   ```
   
   *Windows:*
   ```powershell
   .\run-tests.ps1
   ```

3. **Запустите сервер:**
   
   *Linux/macOS:*
   ```bash
   ./start-server.sh
   ```
   
   *Windows:*
   ```powershell
   .\start-server.ps1
   ```

4. **Откройте в браузере:**
   ```
   http://localhost:8080
   ```

    **Учетные данные:**
    - Username: `shiori`
    - Password: `gopher`