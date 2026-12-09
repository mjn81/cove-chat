// One-off: writes the Tidewater copy (empty states, 404, server select, pattern names) in plain language into the five client locales.
// Keeps each file's indent, CRLF line endings and trailing newline. Run from anywhere: node i18n-tidewater.mjs
import fs from 'node:fs';
import path from 'node:path';

const dir = path.resolve(new URL('../../../client-web/src/i18n/locales/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));

const T = {
	en: {
		'settings.chat_bg_cove': 'Coastal', 'settings.chat_bg_botanical': 'Botanical', 'settings.chat_bg_mythic': 'Mythic', 'settings.chat_bg_memphis': 'Memphis',
		'settings.chat_bg_city': 'City', 'settings.chat_bg_studio': 'Studio', 'settings.chat_bg_science': 'Science',
		'sidebar.empty_title': 'No conversations yet', 'sidebar.empty_hint': "Start one and it'll show up here.",
		'search.empty_title': 'No conversations found', 'search.empty_hint': 'Try a different word or check the spelling.',
		'connection.offline_title': "You're offline", 'connection.offline_hint': "We'll reconnect automatically.",
		'serverSelect.title': 'Connect to a server', 'serverSelect.subtitle': "Enter your server's address to continue.",
		'chat.welcome_channel': 'Welcome to #{{name}}!', 'chat.start_channel': 'This is the start of the #{{name}} channel.',
		'devices.keysTitle': 'Your devices hold the keys', 'devices.keysHint': 'Messages are encrypted on this device. Add another device to read them there too.',
		'channel.files.empty': 'No files here yet.', 'channel.files.empty_hint': 'Files, voice notes and media shared in this chat show up here.',
		'friends.no_friends': 'You have no friends added yet.', 'friends.no_friends_hint': 'Add someone to start chatting.',
		'chat.pins.empty': 'No pinned messages', 'chat.pins.empty_hint': 'Pin a message to keep it handy.',
		'notfound.title': 'Page not found', 'notfound.body': "This page doesn't exist or has moved.", 'notfound.label': 'Error 404',
	},
	fa: {
		'settings.chat_bg_cove': 'ساحلی', 'settings.chat_bg_botanical': 'گیاهی', 'settings.chat_bg_mythic': 'اسطوره‌ای', 'settings.chat_bg_memphis': 'ممفیس',
		'settings.chat_bg_city': 'شهر', 'settings.chat_bg_studio': 'استودیو', 'settings.chat_bg_science': 'علم',
		'sidebar.empty_title': 'هنوز گفتگویی ندارید', 'sidebar.empty_hint': 'یکی شروع کنید تا اینجا نمایش داده شود.',
		'search.empty_title': 'گفتگویی پیدا نشد', 'search.empty_hint': 'کلمهٔ دیگری را امتحان کنید یا املا را بررسی کنید.',
		'connection.offline_title': 'شما آفلاین هستید', 'connection.offline_hint': 'به‌طور خودکار دوباره متصل می‌شویم.',
		'serverSelect.title': 'اتصال به سرور', 'serverSelect.subtitle': 'برای ادامه، نشانی سرور خود را وارد کنید.',
		'chat.welcome_channel': 'به #{{name}} خوش آمدید!', 'chat.start_channel': 'این آغاز کانال #{{name}} است.',
		'devices.keysTitle': 'کلیدها در اختیار دستگاه‌های شماست', 'devices.keysHint': 'پیام‌ها روی این دستگاه رمزگذاری می‌شوند. برای خواندن آن‌ها در دستگاه دیگر، آن را اضافه کنید.',
		'channel.files.empty': 'هنوز فایلی وجود ندارد.', 'channel.files.empty_hint': 'فایل‌ها، پیام‌های صوتی و رسانه‌هایی که در این گفتگو ارسال شوند اینجا نمایش داده می‌شوند.',
		'friends.no_friends': 'هنوز دوستی اضافه نکرده‌اید.', 'friends.no_friends_hint': 'برای شروع گفتگو، کسی را اضافه کنید.',
		'chat.pins.empty': 'پیام سنجاق‌شده‌ای وجود ندارد', 'chat.pins.empty_hint': 'پیامی را سنجاق کنید تا همیشه در دسترس باشد.',
		'notfound.title': 'صفحه پیدا نشد', 'notfound.body': 'این صفحه وجود ندارد یا جابه‌جا شده است.', 'notfound.label': 'خطای ۴۰۴',
	},
	ar: {
		'settings.chat_bg_cove': 'ساحلي', 'settings.chat_bg_botanical': 'نباتي', 'settings.chat_bg_mythic': 'أسطوري', 'settings.chat_bg_memphis': 'ممفيس',
		'settings.chat_bg_city': 'المدينة', 'settings.chat_bg_studio': 'الاستوديو', 'settings.chat_bg_science': 'العلوم',
		'sidebar.empty_title': 'لا توجد محادثات بعد', 'sidebar.empty_hint': 'ابدأ محادثة وستظهر هنا.',
		'search.empty_title': 'لم يتم العثور على محادثات', 'search.empty_hint': 'جرّب كلمة أخرى أو تحقّق من الإملاء.',
		'connection.offline_title': 'أنت غير متصل', 'connection.offline_hint': 'سنعيد الاتصال تلقائيًا.',
		'serverSelect.title': 'الاتصال بخادم', 'serverSelect.subtitle': 'أدخل عنوان الخادم للمتابعة.',
		'chat.welcome_channel': 'مرحبًا بك في #{{name}}!', 'chat.start_channel': 'هذه بداية قناة #{{name}}.',
		'devices.keysTitle': 'المفاتيح بحوزة أجهزتك', 'devices.keysHint': 'الرسائل مشفّرة على هذا الجهاز. أضف جهازًا آخر لقراءتها عليه أيضًا.',
		'channel.files.empty': 'لا توجد ملفات بعد.', 'channel.files.empty_hint': 'الملفات والرسائل الصوتية والوسائط المشاركة في هذه المحادثة تظهر هنا.',
		'friends.no_friends': 'لم تضف أي أصدقاء بعد.', 'friends.no_friends_hint': 'أضف شخصًا لبدء المحادثة.',
		'chat.pins.empty': 'لا توجد رسائل مثبّتة', 'chat.pins.empty_hint': 'ثبّت رسالة لتبقى في متناولك.',
		'notfound.title': 'الصفحة غير موجودة', 'notfound.body': 'هذه الصفحة غير موجودة أو تم نقلها.', 'notfound.label': 'خطأ 404',
	},
	ru: {
		'settings.chat_bg_cove': 'Побережье', 'settings.chat_bg_botanical': 'Ботаника', 'settings.chat_bg_mythic': 'Мифы', 'settings.chat_bg_memphis': 'Мемфис',
		'settings.chat_bg_city': 'Город', 'settings.chat_bg_studio': 'Студия', 'settings.chat_bg_science': 'Наука',
		'sidebar.empty_title': 'Пока нет бесед', 'sidebar.empty_hint': 'Начните новую, и она появится здесь.',
		'search.empty_title': 'Беседы не найдены', 'search.empty_hint': 'Попробуйте другое слово или проверьте написание.',
		'connection.offline_title': 'Нет подключения', 'connection.offline_hint': 'Мы переподключимся автоматически.',
		'serverSelect.title': 'Подключение к серверу', 'serverSelect.subtitle': 'Введите адрес сервера, чтобы продолжить.',
		'chat.welcome_channel': 'Добро пожаловать в #{{name}}!', 'chat.start_channel': 'Это начало канала #{{name}}.',
		'devices.keysTitle': 'Ключи хранятся на ваших устройствах', 'devices.keysHint': 'Сообщения шифруются на этом устройстве. Добавьте другое устройство, чтобы читать их и там.',
		'channel.files.empty': 'Файлов пока нет.', 'channel.files.empty_hint': 'Файлы, голосовые сообщения и медиа из этого чата появятся здесь.',
		'friends.no_friends': 'Вы еще не добавили друзей.', 'friends.no_friends_hint': 'Добавьте кого-нибудь, чтобы начать общение.',
		'chat.pins.empty': 'Нет закреплённых сообщений', 'chat.pins.empty_hint': 'Закрепите сообщение, чтобы оно всегда было под рукой.',
		'notfound.title': 'Страница не найдена', 'notfound.body': 'Этой страницы нет, или она переехала.', 'notfound.label': 'Ошибка 404',
	},
	tr: {
		'settings.chat_bg_cove': 'Sahil', 'settings.chat_bg_botanical': 'Botanik', 'settings.chat_bg_mythic': 'Mitik', 'settings.chat_bg_memphis': 'Memphis',
		'settings.chat_bg_city': 'Şehir', 'settings.chat_bg_studio': 'Stüdyo', 'settings.chat_bg_science': 'Bilim',
		'sidebar.empty_title': 'Henüz sohbet yok', 'sidebar.empty_hint': 'Bir tane başlatın, burada görünsün.',
		'search.empty_title': 'Sohbet bulunamadı', 'search.empty_hint': 'Başka bir kelime deneyin veya yazımı kontrol edin.',
		'connection.offline_title': 'Çevrimdışısınız', 'connection.offline_hint': 'Otomatik olarak yeniden bağlanacağız.',
		'serverSelect.title': 'Bir sunucuya bağlanın', 'serverSelect.subtitle': 'Devam etmek için sunucunuzun adresini girin.',
		'chat.welcome_channel': '#{{name}} kanalına hoş geldiniz!', 'chat.start_channel': 'Burası #{{name}} kanalının başlangıcıdır.',
		'devices.keysTitle': 'Anahtarlar cihazlarınızda', 'devices.keysHint': 'Mesajlar bu cihazda şifrelenir. Onları orada da okumak için başka bir cihaz ekleyin.',
		'channel.files.empty': 'Henüz dosya yok.', 'channel.files.empty_hint': 'Bu sohbette paylaşılan dosyalar, sesli mesajlar ve medya burada görünür.',
		'friends.no_friends': 'Henüz eklenmiş arkadaşınız yok.', 'friends.no_friends_hint': 'Sohbet başlatmak için birini ekleyin.',
		'chat.pins.empty': 'Sabitlenmiş mesaj yok', 'chat.pins.empty_hint': 'Bir mesajı sabitleyin, hep elinizin altında olsun.',
		'notfound.title': 'Sayfa bulunamadı', 'notfound.body': 'Bu sayfa mevcut değil veya taşınmış.', 'notfound.label': 'Hata 404',
	},
};

for (const [lang, entries] of Object.entries(T)) {
	const file = path.join(dir, lang + '.json');
	const raw = fs.readFileSync(file, 'utf8');
	const crlf = raw.includes('\r\n');
	const text = raw.replace(/\r\n/g, '\n');
	const indent = /^\t/m.test(text) ? '\t' : text.match(/^( +)"/m)[1].length;
	const json = JSON.parse(text);
	for (const [key, value] of Object.entries(entries)) {
		const parts = key.split('.');
		let o = json;
		for (const p of parts.slice(0, -1)) o = o[p] ??= {};
		o[parts.at(-1)] = value;
	}
	let out = JSON.stringify(json, null, indent) + '\n';
	if (crlf) out = out.replace(/\n/g, '\r\n');
	fs.writeFileSync(file, out);
	console.log(lang, 'ok');
}
