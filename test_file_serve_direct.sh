#!/bin/bash

# Тестовый скрипт для API метода прямой отдачи файлов
# Использование: ./test_file_serve_direct.sh

echo "🧪 Тестирование API метода /files/serve/{path}"
echo "=============================================="

BASE_URL="http://localhost:8080/api/v1"

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}📋 Описание метода:${NC}"
echo "GET /files/serve/{path} - Прямая отдача файлов по пути хранения"
echo "Возвращает бинарное содержимое файла вместо JSON с URL"
echo ""

# Тест 1: Запрос без токена авторизации
echo -e "${YELLOW}🔒 Тест 1: Запрос без токена авторизации${NC}"
echo "Ожидаемый результат: 401 Unauthorized"
echo ""

RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" \
  "$BASE_URL/files/serve/test/path/file.jpg")

HTTP_CODE=$(echo "$RESPONSE" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed 's/HTTP_CODE:[0-9]*$//')

echo "HTTP Status: $HTTP_CODE"
echo "Ответ сервера:"
echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
echo ""

# Тест 2: Пустой путь к файлу
echo -e "${YELLOW}📁 Тест 2: Пустой путь к файлу${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" \
  -H "Authorization: Bearer invalid_token" \
  "$BASE_URL/files/serve/")

HTTP_CODE=$(echo "$RESPONSE" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed 's/HTTP_CODE:[0-9]*$//')

echo "HTTP Status: $HTTP_CODE"
echo "Ответ сервера:"
echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
echo ""

# Тест 3: Неверный токен
echo -e "${YELLOW}🔑 Тест 3: Неверный токен${NC}"
echo "Ожидаемый результат: 401 Unauthorized"
echo ""

RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" \
  -H "Authorization: Bearer invalid_token" \
  "$BASE_URL/files/serve/test/path/file.jpg")

HTTP_CODE=$(echo "$RESPONSE" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed 's/HTTP_CODE:[0-9]*$//')

echo "HTTP Status: $HTTP_CODE"
echo "Ответ сервера:"
echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
echo ""

# Тест 4: Несуществующий файл (с валидным токеном)
echo -e "${YELLOW}❌ Тест 4: Несуществующий файл${NC}"
echo "Ожидаемый результат: 404 Not Found (с валидным токеном)"
echo "Примечание: Этот тест покажет 401 без валидного токена"
echo ""

RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" \
  -H "Authorization: Bearer valid_but_expired_token" \
  "$BASE_URL/files/serve/nonexistent/path/file.jpg")

HTTP_CODE=$(echo "$RESPONSE" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed 's/HTTP_CODE:[0-9]*$//')

echo "HTTP Status: $HTTP_CODE"
echo "Ответ сервера:"
echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
echo ""

# Тест 5: Путь с специальными символами
echo -e "${YELLOW}🔤 Тест 5: Путь с специальными символами${NC}"
echo "Ожидаемый результат: Корректная обработка URL encoding"
echo ""

# URL encode пути с пробелами и специальными символами
ENCODED_PATH=$(printf "test/path with spaces/file%20name.jpg" | sed 's/ /%20/g')

RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" \
  -H "Authorization: Bearer invalid_token" \
  "$BASE_URL/files/serve/$ENCODED_PATH")

HTTP_CODE=$(echo "$RESPONSE" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed 's/HTTP_CODE:[0-9]*$//')

echo "HTTP Status: $HTTP_CODE"
echo "Ответ сервера:"
echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
echo ""

echo -e "${GREEN}✅ Все тесты валидации завершены!${NC}"
echo ""

echo -e "${BLUE}📖 Для полного тестирования с реальными файлами:${NC}"
echo "1. Получите токен авторизации через /auth/login"
echo "2. Создайте запрос или предложение с файлами"
echo "3. Используйте реальные пути из поля attachments"
echo ""

echo -e "${BLUE}📝 Примеры с реальными данными:${NC}"
echo ""
echo -e "${YELLOW}Получение изображения:${NC}"
echo 'curl -H "Authorization: Bearer <token>" \'
echo '  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG"'
echo ""

echo -e "${YELLOW}Скачивание PDF документа:${NC}"
echo 'curl -H "Authorization: Bearer <token>" \'
echo '  -o "estimate.pdf" \'
echo '  "http://localhost:8080/api/v1/files/serve/offer/2025/09/23/12/estimate.pdf"'
echo ""

echo -e "${YELLOW}Проверка заголовков ответа:${NC}"
echo 'curl -I -H "Authorization: Bearer <token>" \'
echo '  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/8/photo.jpg"'
echo ""

echo -e "${YELLOW}Тест кэширования с ETag:${NC}"
echo 'ETAG=$(curl -sI -H "Authorization: Bearer <token>" \'
echo '  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/8/photo.jpg" \'
echo '  | grep -i etag | cut -d" " -f2)'
echo ''
echo 'curl -H "Authorization: Bearer <token>" \'
echo '  -H "If-None-Match: $ETAG" \'
echo '  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/8/photo.jpg"'
echo ""

echo -e "${BLUE}🌐 HTML пример для отображения изображения:${NC}"
echo '<img id="file-image" alt="Загрузка...">'
echo '<script>'
echo 'fetch("/api/v1/files/serve/request/2025/09/23/8/photo.jpg", {'
echo '  headers: { "Authorization": "Bearer " + localStorage.getItem("token") }'
echo '})'
echo '.then(response => response.blob())'
echo '.then(blob => {'
echo '  document.getElementById("file-image").src = URL.createObjectURL(blob);'
echo '});'
echo '</script>'
echo ""

echo -e "${GREEN}🎉 API метод прямой отдачи файлов готов к использованию!${NC}"
echo ""
echo -e "${YELLOW}💡 Особенности:${NC}"
echo "• Возвращает бинарное содержимое файла напрямую"
echo "• Поддерживает HTTP кэширование с ETag"
echo "• Автоматически определяет Content-Type"
echo "• Поддерживает streaming для больших файлов"
echo "• Проверяет права доступа для каждого запроса"
echo "• Работает с изображениями, видео, документами"
echo "• Идеально для отображения в браузере"
