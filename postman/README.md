# Baimir Platform API - Postman Collection

Полная коллекция Postman для тестирования API платформы Baimir - системы для подключения владельцев заводов с инженерами для ремонта промышленного оборудования.

## 📁 Структура файлов

```
postman/
├── Baimir_API_Collection.json          # Основная коллекция API
├── environments/
│   ├── Local_Environment.json          # Локальное окружение
│   └── Production_Environment.json     # Продакшен окружение
└── README.md                          # Данная инструкция
```

## 🚀 Быстрый старт

### 1. Импорт в Postman

1. Откройте Postman
2. Нажмите **Import** в левом верхнем углу
3. Перетащите файл `Baimir_API_Collection.json` или выберите его через **Upload Files**
4. Импортируйте окружения:
   - `environments/Local_Environment.json`
   - `environments/Production_Environment.json`

### 2. Настройка окружения

**Для локальной разработки:**
- Выберите окружение **"Baimir Local Environment"**
- Base URL: `http://localhost:8080`

**Для продакшена:**
- Выберите окружение **"Baimir Production Environment"**
- Base URL: `https://api.baimir.com`

### 3. Аутентификация

1. Перейдите в папку **Authentication**
2. Выполните запрос **"Register User"** для создания нового пользователя
3. Выполните запрос **"Login User"** - токены автоматически сохранятся в переменные окружения
4. Все остальные запросы будут использовать сохраненный `access_token`

## 📋 Структура коллекции

### 🔐 Authentication
- **Register User** - Регистрация нового пользователя
- **Login User** - Вход в систему (автоматически сохраняет токены)
- **Refresh Token** - Обновление токена доступа
- **Logout** - Выход из системы

### 👥 Users
- **Get Current User Profile** - Получение профиля текущего пользователя
- **Update User Profile** - Обновление профиля
- **Get All Users** - Список всех пользователей (с фильтрацией)
- **Get User by ID** - Получение пользователя по ID
- **Update User** - Обновление пользователя
- **Delete User** - Удаление пользователя
- **Get User Statistics** - Статистика пользователей

### 🏭 Machines
- **Create Machine** - Создание новой машины
- **Get All Machines** - Список всех машин (с фильтрацией)
- **Get Machine by ID** - Получение машины по ID
- **Update Machine** - Обновление машины
- **Delete Machine** - Удаление машины
- **Get Machine Statistics** - Статистика машин

### 📋 Requests
- **Create Request** - Создание заявки на ремонт
- **Get All Requests** - Список всех заявок (с фильтрацией)
- **Get Request by ID** - Получение заявки по ID
- **Update Request** - Обновление заявки
- **Delete Request** - Удаление заявки
- **Update Request Status** - Изменение статуса заявки
- **Get Request Statistics** - Статистика заявок

### 💰 Offers
- **Create Offer** - Создание предложения
- **Get All Offers** - Список всех предложений
- **Get Offer by ID** - Получение предложения по ID
- **Update Offer** - Обновление предложения
- **Accept Offer** - Принятие предложения
- **Get Offers by Request** - Предложения по заявке

### 💬 Messages
- **Send Message** - Отправка сообщения
- **Get Messages by Request** - Сообщения по заявке
- **Get All Messages** - Все сообщения пользователя
- **Mark Message as Read** - Отметить сообщение как прочитанное
- **Delete Message** - Удаление сообщения

### 📁 Files
- **Upload File** - Загрузка файла
- **Get All Files** - Список всех файлов
- **Get File by ID** - Получение файла по ID
- **Download File** - Скачивание файла
- **Get File URL** - Получение URL файла
- **Update File** - Обновление метаданных файла
- **Delete File** - Удаление файла

### 🔔 Notifications
- **Get All Notifications** - Список уведомлений
- **Get Notification by ID** - Получение уведомления по ID
- **Mark Notification as Read** - Отметить как прочитанное
- **Mark All Notifications as Read** - Отметить все как прочитанные
- **Delete Notification** - Удаление уведомления

### 📊 Reports
- **Create Custom Report** - Создание пользовательского отчета
- **Get All Reports** - Список всех отчетов
- **Get Report by ID** - Получение отчета по ID
- **Generate Report** - Генерация отчета
- **Download Report** - Скачивание отчета
- **Create Requests Report** - Отчет по заявкам
- **Create Revenue Report** - Отчет по доходам

### 🔧 Repair History
- **Create Repair History** - Создание записи истории ремонта
- **Get All Repair Histories** - Список всех записей
- **Get Repair History by ID** - Получение записи по ID
- **Get Repair Histories by Machine** - История ремонтов машины
- **Get Repair Histories by Request** - История ремонтов по заявке
- **Update Repair History** - Обновление записи

### ❤️ Health Check & System
- **Health Check** - Проверка состояния системы
- **API Info** - Информация об API

## 🔧 Переменные окружения

Коллекция использует следующие переменные:

| Переменная | Описание |
|------------|----------|
| `base_url` | Базовый URL API |
| `access_token` | JWT токен доступа |
| `refresh_token` | JWT токен обновления |
| `user_id` | ID текущего пользователя |
| `machine_id` | ID машины для тестов |
| `request_id` | ID заявки для тестов |
| `offer_id` | ID предложения для тестов |
| `message_id` | ID сообщения для тестов |
| `file_id` | ID файла для тестов |
| `notification_id` | ID уведомления для тестов |
| `report_id` | ID отчета для тестов |
| `repair_history_id` | ID записи истории ремонта |

## 🎯 Автоматизация

Коллекция включает автоматические скрипты:

- **Автоматическое сохранение токенов** при входе в систему
- **Автоматическое сохранение ID** созданных ресурсов
- **Автоматическая установка заголовков** авторизации

## 📝 Примеры использования

### Типичный workflow:

1. **Регистрация/Вход**
   ```
   POST /api/v1/auth/register
   POST /api/v1/auth/login
   ```

2. **Создание машины**
   ```
   POST /api/v1/machines
   ```

3. **Создание заявки на ремонт**
   ```
   POST /api/v1/requests
   ```

4. **Создание предложения**
   ```
   POST /api/v1/offers
   ```

5. **Обмен сообщениями**
   ```
   POST /api/v1/messages
   GET /api/v1/requests/{id}/messages
   ```

6. **Принятие предложения и создание истории ремонта**
   ```
   PUT /api/v1/offers/{id}/status
   POST /api/v1/repair-histories
   ```

## 🚨 Важные замечания

- Все защищенные endpoints требуют JWT токен в заголовке `Authorization: Bearer {token}`
- Токены автоматически устанавливаются после успешного входа
- Для загрузки файлов используется `multipart/form-data`
- Все даты должны быть в формате ISO 8601 (RFC 3339)
- ID ресурсов автоматически сохраняются в переменные окружения

## 🔄 Обновление токенов

Если токен истек, используйте запрос **"Refresh Token"** из папки Authentication.

## 🧪 Автоматизированное тестирование

### Коллекция тестов
Файл `Baimir_API_Tests.json` содержит автоматизированные тесты для проверки функциональности API.

### Запуск тестов через Newman (CLI)

1. Установите Newman:
   ```bash
   npm install -g newman
   ```

2. Запустите тесты для локального окружения:
   ```bash
   newman run Baimir_API_Collection.json \
     -e environments/Local_Environment.json \
     --reporters cli,html \
     --reporter-html-export test-results.html
   ```

3. Запустите тесты для продакшена:
   ```bash
   newman run Baimir_API_Collection.json \
     -e environments/Production_Environment.json \
     --reporters cli,html \
     --reporter-html-export prod-test-results.html
   ```

### Запуск тестов в Postman

1. Импортируйте коллекцию `Baimir_API_Tests.json`
2. Выберите нужное окружение
3. Нажмите "Run collection" в правом верхнем углу
4. Настройте параметры запуска и нажмите "Run Baimir Platform API - Automated Tests"

## 📊 Тестовые данные

Файл `test-data-examples.json` содержит примеры тестовых данных для всех типов ресурсов:

- **Пользователи** (владельцы заводов и инженеры)
- **Машины** (CNC станки, промышленные роботы)
- **Заявки** (срочные ремонты, плановое ТО)
- **Предложения** (с детализацией стоимости)
- **Сообщения** (вопросы и уточнения)
- **История ремонтов** (завершенные работы)
- **Отчеты** (месячные сводки, анализ доходов)

## 🔧 Настройка CI/CD

### GitHub Actions пример:

```yaml
name: API Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Install Newman
        run: npm install -g newman
      - name: Run API Tests
        run: |
          newman run postman/Baimir_API_Collection.json \
            -e postman/environments/Local_Environment.json \
            --reporters cli,junit \
            --reporter-junit-export results.xml
```

## 📞 Поддержка

При возникновении проблем с API:
1. Проверьте Health Check endpoint
2. Убедитесь в правильности токенов авторизации
3. Проверьте формат отправляемых данных
4. Обратитесь к документации API или логам приложения
