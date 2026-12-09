// One-off: writes the Tidewater copy (empty states, 404, server select, pattern names) into the five client locales.
// Keeps each file's indent, CRLF line endings and trailing newline. Run from anywhere: node i18n-tidewater.mjs
import fs from 'node:fs';
import path from 'node:path';

const dir = path.resolve(new URL('../../../client-web/src/i18n/locales/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));

const T = {
	en: {
		'settings.chat_bg_cove': 'Coastal', 'settings.chat_bg_botanical': 'Botanical', 'settings.chat_bg_mythic': 'Mythic', 'settings.chat_bg_memphis': 'Memphis',
		'settings.chat_bg_city': 'City', 'settings.chat_bg_studio': 'Studio', 'settings.chat_bg_science': 'Science',
		'sidebar.empty_title': 'Your cove is quiet', 'sidebar.empty_hint': 'Start a chat and the first message will wash ashore.',
		'search.empty_title': 'Nothing on the horizon', 'search.empty_hint': 'No matches for that. Try another word or check the spelling.',
		'connection.offline_title': 'The lighthouse is dark', 'connection.offline_hint': "Reconnecting… We'll pick up where you left off.",
		'serverSelect.title': 'Where are we heading today?', 'serverSelect.subtitle': "Enter your server's address to come into harbour.",
		'chat.welcome_channel': 'Welcome to #{{name}}', 'chat.start_channel': 'This is where the channel begins. Tie up and say hello.',
		'devices.keysTitle': 'Your keys stay with you', 'devices.keysHint': 'Messages are sealed on this device. Add another device to read them there too.',
		'channel.files.empty': 'Nothing washed up yet', 'channel.files.empty_hint': 'Files shared in this chat will collect here.',
		'friends.no_friends': "No one's moored here yet", 'friends.no_friends_hint': 'Invite someone to share the harbour.',
		'chat.pins.empty': 'Nothing anchored', 'chat.pins.empty_hint': 'Pin a message to keep it close.',
		'notfound.title': "You've sailed off the map", 'notfound.body': "This page isn't on any chart. Let's get you back to harbour.", 'notfound.label': 'Error 404',
	},
	fa: {
		'settings.chat_bg_cove': 'ساحلی', 'settings.chat_bg_botanical': 'گیاهی', 'settings.chat_bg_mythic': 'اسطوره‌ای', 'settings.chat_bg_memphis': 'ممفیس',
		'settings.chat_bg_city': 'شهر', 'settings.chat_bg_studio': 'استودیو', 'settings.chat_bg_science': 'علم',
		'sidebar.empty_title': 'خلیج شما آرام است', 'sidebar.empty_hint': 'گفتگویی شروع کنید تا نخستین پیام مثل موجی به ساحل برسد.',
		'search.empty_title': 'چیزی در افق نیست', 'search.empty_hint': 'نتیجه‌ای پیدا نشد. کلمهٔ دیگری را امتحان کنید یا املا را بررسی کنید.',
		'connection.offline_title': 'فانوس دریایی خاموش است', 'connection.offline_hint': 'در حال اتصال مجدد… از همان‌جا که بودید ادامه می‌دهیم.',
		'serverSelect.title': 'امروز کجا می‌رویم؟', 'serverSelect.subtitle': 'نشانی سرور خود را وارد کنید تا به بندر برسید.',
		'chat.welcome_channel': 'به #{{name}} خوش آمدید', 'chat.start_channel': 'کانال از اینجا شروع می‌شود. لنگر بیندازید و سلام کنید.',
		'devices.keysTitle': 'کلیدهایتان نزد خودتان می‌ماند', 'devices.keysHint': 'پیام‌ها روی این دستگاه مهروموم می‌شوند. دستگاه دیگری اضافه کنید تا آنجا هم بتوانید آن‌ها را بخوانید.',
		'channel.files.empty': 'هنوز چیزی به ساحل نرسیده', 'channel.files.empty_hint': 'فایل‌هایی که در این گفتگو ارسال شوند اینجا جمع می‌شوند.',
		'friends.no_friends': 'هنوز کسی اینجا لنگر نینداخته', 'friends.no_friends_hint': 'کسی را دعوت کنید تا بندر را با شما سهیم شود.',
		'chat.pins.empty': 'چیزی لنگر نینداخته', 'chat.pins.empty_hint': 'پیامی را سنجاق کنید تا نزدیک شما بماند.',
		'notfound.title': 'از روی نقشه بیرون رفته‌اید', 'notfound.body': 'این صفحه روی هیچ نقشه‌ای نیست. بیایید شما را به بندر برگردانیم.', 'notfound.label': 'خطای ۴۰۴',
	},
	ar: {
		'settings.chat_bg_cove': 'ساحلي', 'settings.chat_bg_botanical': 'نباتي', 'settings.chat_bg_mythic': 'أسطوري', 'settings.chat_bg_memphis': 'ممفيس',
		'settings.chat_bg_city': 'المدينة', 'settings.chat_bg_studio': 'الاستوديو', 'settings.chat_bg_science': 'العلوم',
		'sidebar.empty_title': 'خليجك هادئ', 'sidebar.empty_hint': 'ابدأ محادثة وستصل الرسالة الأولى مع الموج إلى الشاطئ.',
		'search.empty_title': 'لا شيء في الأفق', 'search.empty_hint': 'لا نتائج مطابقة. جرّب كلمة أخرى أو تحقّق من الإملاء.',
		'connection.offline_title': 'المنارة مظلمة', 'connection.offline_hint': 'جارٍ إعادة الاتصال… سنكمل من حيث توقفت.',
		'serverSelect.title': 'إلى أين سنتجه اليوم؟', 'serverSelect.subtitle': 'أدخل عنوان خادمك لتدخل الميناء.',
		'chat.welcome_channel': 'مرحبًا بك في #{{name}}', 'chat.start_channel': 'هنا تبدأ القناة. اربط قاربك وقل مرحبًا.',
		'devices.keysTitle': 'مفاتيحك تبقى معك', 'devices.keysHint': 'الرسائل مؤمَّنة على هذا الجهاز. أضف جهازًا آخر لتقرأها عليه أيضًا.',
		'channel.files.empty': 'لم يصل شيء إلى الشاطئ بعد', 'channel.files.empty_hint': 'الملفات المشاركة في هذه المحادثة ستتجمّع هنا.',
		'friends.no_friends': 'لم يرسُ أحد هنا بعد', 'friends.no_friends_hint': 'ادعُ أحدًا ليشاركك الميناء.',
		'chat.pins.empty': 'لا شيء مُرسى', 'chat.pins.empty_hint': 'ثبّت رسالة لتبقى قريبة منك.',
		'notfound.title': 'أبحرتَ خارج الخريطة', 'notfound.body': 'هذه الصفحة ليست على أي خريطة. لنُعدك إلى الميناء.', 'notfound.label': 'خطأ 404',
	},
	ru: {
		'settings.chat_bg_cove': 'Побережье', 'settings.chat_bg_botanical': 'Ботаника', 'settings.chat_bg_mythic': 'Мифы', 'settings.chat_bg_memphis': 'Мемфис',
		'settings.chat_bg_city': 'Город', 'settings.chat_bg_studio': 'Студия', 'settings.chat_bg_science': 'Наука',
		'sidebar.empty_title': 'В вашей бухте тихо', 'sidebar.empty_hint': 'Начните чат, и первое сообщение выплеснется на берег.',
		'search.empty_title': 'На горизонте пусто', 'search.empty_hint': 'Совпадений нет. Попробуйте другое слово или проверьте написание.',
		'connection.offline_title': 'Маяк не горит', 'connection.offline_hint': 'Переподключение… Продолжим с того места, где вы остановились.',
		'serverSelect.title': 'Куда сегодня отправимся?', 'serverSelect.subtitle': 'Введите адрес вашего сервера, чтобы войти в гавань.',
		'chat.welcome_channel': 'Добро пожаловать в #{{name}}', 'chat.start_channel': 'Здесь начинается канал. Швартуйтесь и поздоровайтесь.',
		'devices.keysTitle': 'Ваши ключи остаются у вас', 'devices.keysHint': 'Сообщения запечатаны на этом устройстве. Добавьте ещё одно устройство, чтобы читать их и там.',
		'channel.files.empty': 'Пока ничего не прибило к берегу', 'channel.files.empty_hint': 'Файлы, отправленные в этом чате, будут собираться здесь.',
		'friends.no_friends': 'Здесь пока никто не пришвартовался', 'friends.no_friends_hint': 'Пригласите кого-нибудь разделить гавань.',
		'chat.pins.empty': 'Ничего не закреплено', 'chat.pins.empty_hint': 'Закрепите сообщение, чтобы оно было под рукой.',
		'notfound.title': 'Вы уплыли за край карты', 'notfound.body': 'Этой страницы нет ни на одной карте. Давайте вернём вас в гавань.', 'notfound.label': 'Ошибка 404',
	},
	tr: {
		'settings.chat_bg_cove': 'Sahil', 'settings.chat_bg_botanical': 'Botanik', 'settings.chat_bg_mythic': 'Mitik', 'settings.chat_bg_memphis': 'Memphis',
		'settings.chat_bg_city': 'Şehir', 'settings.chat_bg_studio': 'Stüdyo', 'settings.chat_bg_science': 'Bilim',
		'sidebar.empty_title': 'Koyunuz sessiz', 'sidebar.empty_hint': 'Bir sohbet başlatın, ilk mesaj kıyıya vursun.',
		'search.empty_title': 'Ufukta hiçbir şey yok', 'search.empty_hint': 'Eşleşme bulunamadı. Başka bir kelime deneyin veya yazımı kontrol edin.',
		'connection.offline_title': 'Fener sönük', 'connection.offline_hint': 'Yeniden bağlanılıyor… Kaldığınız yerden devam edeceğiz.',
		'serverSelect.title': 'Bugün nereye gidiyoruz?', 'serverSelect.subtitle': 'Limana girmek için sunucunuzun adresini girin.',
		'chat.welcome_channel': '#{{name}} kanalına hoş geldiniz', 'chat.start_channel': 'Kanal burada başlıyor. Demir atın ve merhaba deyin.',
		'devices.keysTitle': 'Anahtarlarınız sizde kalır', 'devices.keysHint': 'Mesajlar bu cihazda mühürlenir. Onları orada da okumak için başka bir cihaz ekleyin.',
		'channel.files.empty': 'Henüz kıyıya bir şey vurmadı', 'channel.files.empty_hint': 'Bu sohbette paylaşılan dosyalar burada toplanır.',
		'friends.no_friends': 'Buraya henüz kimse demirlemedi', 'friends.no_friends_hint': 'Limanı paylaşmak için birini davet edin.',
		'chat.pins.empty': 'Hiçbir şey demirlemedi', 'chat.pins.empty_hint': 'Bir mesajı yakında tutmak için sabitleyin.',
		'notfound.title': 'Haritanın dışına yelken açtınız', 'notfound.body': 'Bu sayfa hiçbir haritada yok. Sizi limana geri götürelim.', 'notfound.label': 'Hata 404',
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
