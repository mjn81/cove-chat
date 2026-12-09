---
title: متغيرات البيئة
description: المتغيرات التي يقرؤها الخادم وحاوية عميل الويب.
---

## الخادم

| المتغير | الأثر |
|---|---|
| `COVE_CONFIG` | مسار ملف الإعدادات بدلًا من `./config.toml` |
| `COVE_MASTER_PASSWORD` | يتجاوز `security.master_password`، لإبقاء السر خارج الملف (أسلوب 12-factor) |
| `COVE_BACKUP_PASSPHRASE` | عبارة المرور التي يستخدمها `cove-server restore <file>` |
| `COVE_DATABASE_DSN` | يتجاوز `database.dsn` (سلسلة اتصال PostgreSQL، وتحتوي على كلمة مرور) |
| `COVE_S3_ACCESS_KEY` و`COVE_S3_SECRET_KEY` | يتجاوزان `storage.s3.access_key` و`storage.s3.secret_key` |
| `COVE_REDIS_URL` | يتجاوز `cluster.redis_url`، وهو ما يفعّل [التجميع](/ar/docs/self-hosting/clustering/) |
| `GO_ENV=development` أو `NODE_ENV=development` | وضع التطوير: تسجيل إضافي وواجهة Swagger UI على `/api/docs/` |

## حاوية عميل الويب

| المتغير | الأثر |
|---|---|
| `VITE_API_URL` | العنوان العام لواجهة API. يُستبدل داخل JavaScript المبني عند بدء الحاوية |

كل ما عدا ذلك يُضبط في `config.toml`. راجع [المرجع](../reference/).
