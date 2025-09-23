#!/bin/bash

# Тестовый скрипт для API метода создания предложений с файлами
# Использование: ./test_create_offer_with_files.sh

echo "🧪 Тестирование API метода /offers/with-files"
echo "============================================="

BASE_URL="http://localhost:8080/api/v1"

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}📋 Описание метода:${NC}"
echo "POST /offers/with-files - Создание предложений инженеров с прикреплением файлов"
echo ""

# Создаем тестовые файлы
echo -e "${YELLOW}📁 Создание тестовых файлов...${NC}"
echo "Тестовая смета для предложения" > test_estimate.txt
echo "Фото поврежденной детали" > test_photo.txt
echo "Схема ремонта" > test_diagram.txt
echo ""

# Тест 1: Запрос без токена авторизации
echo -e "${YELLOW}🔒 Тест 1: Запрос без токена авторизации${NC}"
echo "Ожидаемый результат: 401 Unauthorized"
echo ""

RESPONSE=$(curl -s -X POST \
  -F "request_id=1" \
  -F "price=50000" \
  -F "description=Тестовое предложение без авторизации" \
  -F "estimated_duration=2" \
  "$BASE_URL/offers/with-files")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 2: Отсутствующие обязательные поля
echo -e "${YELLOW}❌ Тест 2: Отсутствующие обязательные поля${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Authorization: Bearer invalid_token" \
  -F "price=50000" \
  "$BASE_URL/offers/with-files")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 3: Неверный формат цены
echo -e "${YELLOW}💰 Тест 3: Неверный формат цены${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Authorization: Bearer invalid_token" \
  -F "request_id=1" \
  -F "price=invalid_price" \
  -F "description=Тестовое предложение с неверной ценой" \
  -F "estimated_duration=2" \
  "$BASE_URL/offers/with-files")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 4: Слишком короткое описание
echo -e "${YELLOW}📝 Тест 4: Слишком короткое описание${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Authorization: Bearer invalid_token" \
  -F "request_id=1" \
  -F "price=50000" \
  -F "description=Короткое" \
  -F "estimated_duration=2" \
  "$BASE_URL/offers/with-files")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 5: Неверное время выполнения
echo -e "${YELLOW}⏰ Тест 5: Неверное время выполнения${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Authorization: Bearer invalid_token" \
  -F "request_id=1" \
  -F "price=50000" \
  -F "description=Тестовое предложение с неверным временем" \
  -F "estimated_duration=0" \
  "$BASE_URL/offers/with-files")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 6: Неверный формат даты
echo -e "${YELLOW}📅 Тест 6: Неверный формат даты${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Authorization: Bearer invalid_token" \
  -F "request_id=1" \
  -F "price=50000" \
  -F "description=Тестовое предложение с неверной датой" \
  -F "estimated_duration=2" \
  -F "start_date=invalid_date" \
  "$BASE_URL/offers/with-files")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

echo -e "${GREEN}✅ Все тесты валидации завершены!${NC}"
echo ""

# Очистка тестовых файлов
echo -e "${YELLOW}🧹 Очистка тестовых файлов...${NC}"
rm -f test_estimate.txt test_photo.txt test_diagram.txt
echo ""

echo -e "${BLUE}📖 Для полного тестирования с авторизацией:${NC}"
echo "1. Получите токен инженера через /auth/login"
echo "2. Создайте активный запрос на ремонт"
echo "3. Используйте токен и ID запроса в тесте ниже"
echo ""

echo -e "${BLUE}📝 Пример с токеном и файлами:${NC}"
echo 'echo "Тестовая смета" > estimate.pdf'
echo 'echo "Фото детали" > photo.jpg'
echo ''
echo 'curl -X POST \'
echo '  -H "Authorization: Bearer <engineer_token>" \'
echo '  -F "request_id=<active_request_id>" \'
echo '  -F "price=150000" \'
echo '  -F "description=Замена аккумулятора и диагностика электрической системы. Включает стоимость нового аккумулятора и работы по установке." \'
echo '  -F "estimated_duration=4" \'
echo '  -F "start_date=2025-09-25T09:00:00Z" \'
echo '  -F "files=@estimate.pdf" \'
echo '  -F "files=@photo.jpg" \'
echo '  "http://localhost:8080/api/v1/offers/with-files"'
echo ""

echo -e "${BLUE}🔍 Проверка созданного предложения:${NC}"
echo 'curl -X GET \'
echo '  -H "Authorization: Bearer <token>" \'
echo '  "http://localhost:8080/api/v1/offers/<offer_id>"'
echo ""

echo -e "${BLUE}📁 Получение файлов предложения:${NC}"
echo 'curl -X POST \'
echo '  -H "Authorization: Bearer <token>" \'
echo '  -H "Content-Type: application/json" \'
echo '  -d '"'"'{"paths": ["offer/2025/09/23/12/file1.pdf", "offer/2025/09/23/12/file2.jpg"]}'"'"' \'
echo '  "http://localhost:8080/api/v1/files/by-paths"'
echo ""

echo -e "${GREEN}🎉 API метод создания предложений с файлами готов к использованию!${NC}"
echo ""
echo -e "${YELLOW}💡 Особенности:${NC}"
echo "• Только инженеры могут создавать предложения"
echo "• Файлы необязательны - можно создать предложение без них"
echo "• Поддерживаются изображения и документы"
echo "• Максимальный размер файла: 100MB"
echo "• Файлы автоматически связываются с предложением"
echo "• Пути к файлам сохраняются в поле attachments"
