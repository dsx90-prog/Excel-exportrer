Как это работает?
1.	Получаем OAuth-токен в Яндекс.OAuth. https://oauth.yandex.ru/
2.	Создаем объект YandexSave с именем файла, путем и токеном.
3.	Метод Save:
•	Запрашивает ссылку для загрузки у API Яндекс.Диска.
•	Загружает файл по полученной ссылке.
•	Возвращает путь к файлу в облаке.


https://yandex.ru/dev/disk-api/doc/ru/concepts/quickstart#oauth

### Получить OAuth-токен через браузер

```
https://oauth.yandex.ru/authorize?response_type=token&client_id=ВАШ_CLIENT_ID
```

После подтверждения вас перенаправит на URL с токеном
```
https://oauth.yandex.ru/redirect#access_token=1234567890abcdef&token_type=bearer&expires_in=31536000
```
Копируйте значение access_token=1234567890abcdef.

### Как получить токен через терминал (cURL)

Если нет браузера, выполните в терминале:
```sh
curl -X POST \
  https://oauth.yandex.ru/token \
  -d "grant_type=client_credentials" \
  -d "client_id=ВАШ_CLIENT_ID" \
  -d "client_secret=ВАШ_CLIENT_SECRET"
```
ответ:
```json
{
  "access_token": "1234567890abcdef",
  "token_type": "bearer",
  "expires_in": 31536000
}
```

Этот токен нужно передать приложению
```go
yandexDrive := YandexDoc("example.xlsx", "example.xlsx", "1234567890abcdef")
```

