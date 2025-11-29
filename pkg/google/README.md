JSON-файл с ключами (credentials.json) содержит учетные данные сервисного аккаунта и выглядит примерно так:

```json
{
  "type": "service_account",
  "project_id": "your-project-id",
  "private_key_id": "your-private-key-id",
  "private_key": "-----BEGIN PRIVATE KEY-----\nYOUR_PRIVATE_KEY_HERE\n-----END PRIVATE KEY-----\n",
  "client_email": "your-service-account@your-project-id.iam.gserviceaccount.com",
  "client_id": "your-client-id",
  "auth_uri": "https://accounts.google.com/o/oauth2/auth",
  "token_uri": "https://oauth2.googleapis.com/token",
  "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
  "client_x509_cert_url": "https://www.googleapis.com/robot/v1/metadata/x509/your-service-account%40your-project-id.iam.gserviceaccount.com"
}
```

Как получить этот файл?
1.	Создать сервисный аккаунт в Google Cloud Console https://console.cloud.google.com/
•	Перейди в Google Cloud Console.
•	Выбери свой проект или создай новый.
•	Перейди в API & Services > Credentials.
•	Нажми Create Credentials > Service Account.
•	Дай аккаунту имя и права (например, “Editor” или “Owner” для полного доступа).
•	Создай и скачай JSON-файл с ключами.

2.	Выдать доступ сервисному аккаунту к Google Drive https://drive.google.com/
•	Перейди в Google Drive.
•	Создай папку, куда будут загружаться файлы.
•	Нажми “Поделиться” (Share).
•	Введи your-service-account@your-project-id.iam.gserviceaccount.com и дай права Editor.

Роли:
•	"reader" – только просмотр
•	"writer" – редактирование
•	"owner" – полный доступ