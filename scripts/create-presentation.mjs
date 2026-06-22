import PptxGenJS from 'pptxgenjs';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT  = path.resolve(__dirname, '..');
const ICONS = path.join(ROOT, 'icons');
const LOGO  = path.join(ROOT, '1.png');
const SCREE = path.join(ROOT, '2.png');
const OUT   = path.join(ROOT, 'Презентация_Deploify_v2.pptx');

const ic = n => path.join(ICONS, n);  // shorthand

// ── палитра ────────────────────────────────────────────
const BRAND   = '8B5CF6';   // фирменный фиолетовый
const BRAND_L = 'F5F3FF';   // очень светло-фиолетовый (фон карточек)
const BRAND_D = '6D28D9';   // тёмный фиолетовый (акценты)
const BLACK   = '111827';   // заголовки
const DGRAY   = '374151';   // основной текст
const MGRAY   = '9CA3AF';   // подписи, мелкий текст
const LGRAY   = 'F3F4F6';   // лёгкий фон строк таблиц
const BORDER  = 'E5E7EB';   // граница
const WHITE   = 'FFFFFF';
const FONT    = 'Times New Roman';

const pptx = new PptxGenJS();
pptx.layout = 'LAYOUT_16x9';
pptx.author = 'Deploify';
pptx.title  = 'ВКР — Система Deploify';

// ── утилиты ────────────────────────────────────────────
const newSlide = () => {
  const s = pptx.addSlide();
  s.background = { color: WHITE };
  return s;
};

const addLogo = s => s.addImage({ path: LOGO, x: 8.95, y: 0.12, w: 0.90, h: 0.90 });

/** Тонкая линия под шапкой */
const headerLine = s =>
  s.addShape(pptx.ShapeType.rect, {
    x: 0, y: 0.95, w: 10, h: 0.03,
    fill: { color: BORDER }, line: { color: BORDER, width: 0 },
  });

/** Заголовок слайда — ЧЁРНЫЙ */
const slideTitle = (s, text) => {
  addLogo(s);
  headerLine(s);
  s.addText(text, {
    x: 0.32, y: 0.04, w: 8.5, h: 0.88,
    fontFace: FONT, fontSize: 26, bold: true, color: BLACK,
    valign: 'middle', margin: 0,
  });
  // тонкая цветная полоска под заголовком
  s.addShape(pptx.ShapeType.rect, {
    x: 0.32, y: 0.90, w: 1.50, h: 0.035,
    fill: { color: BRAND }, line: { color: BRAND, width: 0 },
  });
};

/** Нумерованная карточка задачи */
const taskCard = (s, num, text, x, y, w = 4.72) => {
  s.addShape(pptx.ShapeType.roundRect, {
    x, y, w, h: 0.72,
    fill: { color: WHITE },
    line: { color: BORDER, width: 1 },
    rectRadius: 0.07,
  });
  // номер в кружке
  s.addShape(pptx.ShapeType.ellipse, {
    x: x + 0.10, y: y + 0.10, w: 0.50, h: 0.50,
    fill: { color: BRAND_D }, line: { color: BRAND_D, width: 0 },
  });
  s.addText(String(num).padStart(2, '0'), {
    x: x + 0.10, y: y + 0.10, w: 0.50, h: 0.50,
    fontFace: FONT, fontSize: 14, bold: true, color: WHITE,
    align: 'center', valign: 'middle', margin: 0,
  });
  s.addText(text, {
    x: x + 0.73, y: y + 0.08, w: w - 0.84, h: 0.56,
    fontFace: FONT, fontSize: 14, color: DGRAY,
    valign: 'middle', margin: 0, lineSpacing: 19,
  });
};

/** Карточка актуальности / функционала */
const featureCard = (s, iconFile, title, body, x, y, w = 4.55, h = 1.62) => {
  s.addShape(pptx.ShapeType.roundRect, {
    x, y, w, h,
    fill: { color: WHITE },
    line: { color: BORDER, width: 1 },
    rectRadius: 0.10,
  });
  // иконка из сайта
  s.addImage({ path: ic(iconFile), x: x + 0.16, y: y + 0.18, w: 0.38, h: 0.38 });
  // заголовок карточки — ЧЁРНЫЙ жирный
  s.addText(title, {
    x: x + 0.66, y: y + 0.14, w: w - 0.78, h: 0.42,
    fontFace: FONT, fontSize: 15, bold: true, color: BLACK,
    valign: 'middle', margin: 0,
  });
  // разделитель
  s.addShape(pptx.ShapeType.rect, {
    x: x + 0.16, y: y + 0.60, w: w - 0.32, h: 0.02,
    fill: { color: BORDER }, line: { color: BORDER, width: 0 },
  });
  s.addText(body, {
    x: x + 0.16, y: y + 0.68, w: w - 0.30, h: h - 0.78,
    fontFace: FONT, fontSize: 13, color: DGRAY,
    valign: 'top', margin: 0, lineSpacing: 18,
  });
};

/** Заглушка для диаграммы */
const diagramBox = (s, label, x, y, w, h) => {
  s.addShape(pptx.ShapeType.rect, {
    x, y, w, h,
    fill: { color: BRAND_L },
    line: { color: BRAND, width: 1, dashType: 'dash' },
  });
  s.addText(label, {
    x: x + 0.15, y: y + 0.15, w: w - 0.30, h: h - 0.30,
    fontFace: FONT, fontSize: 12, italic: false, color: DGRAY,
    valign: 'top', margin: 0, lineSpacing: 17,
  });
};

/** Заголовок раздела внутри слайда */
const sectionLabel = (s, text, x, y, w = 8.60) =>
  s.addText(text, {
    x, y, w, h: 0.30,
    fontFace: FONT, fontSize: 13, bold: true, color: BRAND,
    margin: 0, valign: 'middle',
    underline: false,
  });

// хелпер строк таблицы
const thRow = cells => cells.map(t => ({
  text: t,
  options: { bold: true, color: WHITE, fill: { color: BRAND_D }, fontFace: FONT, fontSize: 13, align: 'center' },
}));
const tdRow = (cells, alt = false, firstBold = false) => cells.map((t, i) => ({
  text: t,
  options: {
    color: i === 0 && firstBold ? BRAND_D : DGRAY,
    bold: i === 0 && firstBold,
    fill: { color: alt ? BRAND_L : WHITE },
    fontFace: i === 0 ? FONT : FONT,
    fontSize: 13,
    align: i === 0 ? 'left' : 'center',
  },
}));

// ════════════════════════════════════════════════════════
//  СЛАЙД 1 — ТИТУЛЬНЫЙ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  addLogo(s);

  // Тёмная шапка
  s.addShape(pptx.ShapeType.rect, {
    x: 0, y: 0, w: 10, h: 1.62,
    fill: { color: '111827' }, line: { color: '111827', width: 0 },
  });
  // Тонкая брендовая полоска под шапкой
  s.addShape(pptx.ShapeType.rect, {
    x: 0, y: 1.62, w: 10, h: 0.045,
    fill: { color: BRAND }, line: { color: BRAND, width: 0 },
  });

  s.addText(
    'МИНИСТЕРСТВО ОБРАЗОВАНИЯ КАЛИНИНГРАДСКОЙ ОБЛАСТИ\n' +
    'ГБУ КО ПОО «Колледж информационных технологий и строительства» (КИТиС)',
    {
      x: 0.35, y: 0.08, w: 8.4, h: 1.47,
      fontFace: FONT, fontSize: 13, bold: true, color: WHITE,
      align: 'center', valign: 'middle', margin: 0, lineSpacing: 21,
    }
  );

  // Тема
  s.addText('ВЫПУСКНАЯ КВАЛИФИКАЦИОННАЯ РАБОТА', {
    x: 0.5, y: 1.82, w: 9.0, h: 0.40,
    fontFace: FONT, fontSize: 14, bold: false, color: MGRAY,
    align: 'center', margin: 0,
  });
  s.addText(
    '«Разработка системы автоматизированного\nдеплоя и мониторинга веб-приложений Deploify»',
    {
      x: 0.5, y: 2.28, w: 9.0, h: 1.55,
      fontFace: FONT, fontSize: 26, bold: true, color: BLACK,
      align: 'center', valign: 'middle', margin: 0, lineSpacing: 34,
    }
  );

  // Горизонтальный разделитель
  s.addShape(pptx.ShapeType.rect, {
    x: 1.5, y: 3.96, w: 7.0, h: 0.025,
    fill: { color: BORDER }, line: { color: BORDER, width: 0 },
  });

  s.addText('Специальность 09.02.07 Информационные системы и программирование', {
    x: 0.5, y: 4.05, w: 9.0, h: 0.38,
    fontFace: FONT, fontSize: 14, color: MGRAY, align: 'center', margin: 0,
  });

  s.addText(
    [
      { text: 'Руководитель ВКР:  ', options: { bold: true, color: DGRAY } },
      { text: 'Большакова-Стрекалова А.В.\n', options: { color: BLACK } },
      { text: 'Выполнил(а) студент(ка) 4 курса, группы ИСп22-1:  ', options: { bold: true, color: DGRAY } },
      { text: '[ФИО]', options: { color: BLACK } },
    ],
    {
      x: 0.5, y: 4.55, w: 9.0, h: 0.90,
      fontFace: FONT, fontSize: 16, align: 'center', lineSpacing: 26, margin: 0,
    }
  );

  s.addText('Калининград  2026', {
    x: 0.5, y: 6.90, w: 9.0, h: 0.36,
    fontFace: FONT, fontSize: 14, color: MGRAY, align: 'center', margin: 0,
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 2 — ЦЕЛЬ И ЗАДАЧИ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Цель и задачи исследования');

  // Цель
  sectionLabel(s, 'ЦЕЛЬ', 0.32, 1.05);
  s.addShape(pptx.ShapeType.roundRect, {
    x: 0.32, y: 1.36, w: 9.36, h: 0.88,
    fill: { color: BRAND_L }, line: { color: BRAND, width: 1 }, rectRadius: 0.08,
  });
  s.addImage({ path: ic('target.svg'), x: 0.50, y: 1.56, w: 0.46, h: 0.46 });
  s.addText(
    'Разработка системы Deploify, обеспечивающей подключение репозитория GitHub, ' +
    'автоматический анализ проекта, запуск деплоя, сбор метрик и логов, ' +
    'а также ручное и автоматическое управление откатами.',
    {
      x: 1.08, y: 1.40, w: 8.48, h: 0.80,
      fontFace: FONT, fontSize: 15, color: BLACK, valign: 'middle', margin: 0, lineSpacing: 22,
    }
  );

  sectionLabel(s, 'ЗАДАЧИ', 0.32, 2.40);

  const tasks = [
    'Анализ предметной области и существующих аналогов',
    'Формирование технического задания и выбор стека технологий',
    'Проектирование архитектуры, базы данных и API',
    'Реализация клиентской части (React, Vite)',
    'Реализация серверной части (Go, Gin, PostgreSQL)',
    'Тестирование ключевых сценариев работы системы',
  ];
  const cols = [0.32, 5.04];
  const rowY = [2.72, 3.50, 4.28];
  tasks.forEach((t, i) => {
    taskCard(s, i + 1, t, cols[i < 3 ? 0 : 1], rowY[i % 3], 4.54);
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 3 — АКТУАЛЬНОСТЬ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Актуальность исследования');

  featureCard(s, 'metrics.svg',
    'Рост автоматизации деплоя',
    'Современная разработка требует быстрой доставки изменений. ' +
    'Ручной деплой — источник ошибок и потерь времени в командах любого размера.',
    0.32, 1.05
  );
  featureCard(s, 'code.svg',
    'Избыточность корпоративных решений',
    'GitHub Actions, Jenkins, Argo CD — мощные инструменты, ' +
    'но требуют сложной настройки, знания YAML и отдельной инфраструктуры.',
    5.08, 1.05
  );
  featureCard(s, 'monitor.svg',
    'Разрозненность мониторинга и деплоя',
    'Prometheus и Grafana дают метрики, но не управляют релизами. ' +
    'Пользователь вынужден интегрировать несколько разных систем.',
    0.32, 2.82
  );
  featureCard(s, 'deploy.svg',
    'Потребность в едином инструменте',
    'Для учебных и малых проектов нужен инструмент «репозиторий → деплой → ' +
    'мониторинг → откат» в одном месте, без платного хостинга.',
    5.08, 2.82
  );

  // итоговая строка
  s.addShape(pptx.ShapeType.rect, {
    x: 0.32, y: 4.60, w: 9.36, h: 0.52,
    fill: { color: BRAND_L }, line: { color: BRAND, width: 1 },
  });
  s.addText(
    'Это обосновывает разработку единой системы Deploify: ' +
    'GitHub → Анализ → Деплой (локально / SSH) → Мониторинг → Автооткат',
    {
      x: 0.46, y: 4.60, w: 9.08, h: 0.52,
      fontFace: FONT, fontSize: 14, bold: false, color: BLACK,
      align: 'center', valign: 'middle', margin: 0,
    }
  );
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 4 — АНАЛОГИ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Анализ аналогов разрабатываемого приложения');

  const rows = [
    thRow(['Система', 'Единый\nинтерфейс', 'Авто-\nоткат', 'Мониторинг', 'Локальный\nзапуск', 'Порог\nвхода']),
    tdRow(['GitHub Actions', '—', '—', 'частично', '—', 'высокий'], false, true),
    tdRow(['Jenkins', '—', '—', 'частично', 'да', 'высокий'], true, true),
    tdRow(['Argo CD', 'частично', '—', 'частично', 'сложно', 'высокий'], false, true),
    tdRow(['Vercel / Netlify', 'да', '—', 'минимум', '—', 'низкий'], true, true),
    tdRow(['Prometheus + Grafana', '—', '—', 'да', 'да', 'средний'], false, true),
    [
      { text: 'Deploify (данная работа)', options: { bold: true, color: WHITE, fill: { color: BRAND_D }, fontFace: FONT, fontSize: 13 } },
      ...['да', 'да', 'да', 'да', 'низкий'].map(t => ({
        text: t, options: { bold: true, color: WHITE, fill: { color: BRAND_D }, fontFace: FONT, fontSize: 13, align: 'center' },
      })),
    ],
  ];

  s.addTable(rows, {
    x: 0.32, y: 1.10, w: 9.36,
    colW: [2.68, 1.20, 1.10, 1.40, 1.40, 1.58],
    fontFace: FONT, fontSize: 13,
    border: { type: 'solid', color: BORDER, pt: 0.8 },
    margin: [4, 5, 4, 5],
  });

  s.addText(
    '* Deploify — единственное решение из рассмотренных, объединяющее все ключевые функции при локальном запуске',
    {
      x: 0.32, y: 5.80, w: 9.36, h: 0.38,
      fontFace: FONT, fontSize: 12, italic: true, color: MGRAY,
      valign: 'middle', margin: 0,
    }
  );
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 5 — АРХИТЕКТУРА И ТЕХНОЛОГИИ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Архитектура и технологии');

  // Схема архитектуры — описательный блок
  diagramBox(s,
    'СХЕМА АРХИТЕКТУРЫ — нарисовать в draw.io (вертикальная цепочка блоков со стрелками)\n\n' +
    'Блок 1 — КЛИЕНТ  [браузер]\n' +
    '  React SPA · Vite · TypeScript · axios\n' +
    '  ↕ HTTP REST · Cookie (JWT)\n\n' +
    'Блок 2 — СЕРВЕР  [Go + Gin]\n' +
    '  модули: Auth · Projects · Deployment\n' +
    '  Metrics · Observability · Rollback\n' +
    '  ↕ SQL / PromQL\n\n' +
    'Блок 3 — ДАННЫЕ  [PostgreSQL · Prometheus · Grafana]\n\n' +
    'Боковые стрелки:\n' +
    '  GitHub OAuth  ↔  Server\n' +
    '  Server SSH  ↔  Remote Host (VPS пользователя)',
    0.32, 1.10, 5.32, 5.70
  );

  // Таблица стека
  sectionLabel(s, 'Используемые технологии', 5.84, 1.06, 4.00);

  const tech = [
    ['Клиент',     'React 18, Vite, TypeScript, axios'],
    ['Сервер',     'Go 1.22, Gin, zerolog'],
    ['БД',         'PostgreSQL 15 + миграции'],
    ['Контейнеры', 'Docker 24, Docker Compose'],
    ['Мониторинг', 'Prometheus 2.54, Grafana 11'],
    ['Оповещения', 'Alertmanager, Slack, SMTP'],
    ['Интеграция', 'GitHub OAuth 2.0, REST API'],
    ['SSH-деплой', 'golang.org/x/crypto/ssh'],
  ];
  const trows = [
    thRow(['Слой', 'Технологии']),
    ...tech.map(([a, b], i) => [
      { text: a, options: { bold: true, color: BLACK, fill: { color: i % 2 === 0 ? WHITE : LGRAY }, fontFace: FONT, fontSize: 12 } },
      { text: b, options: { color: DGRAY, fill: { color: i % 2 === 0 ? WHITE : LGRAY }, fontFace: FONT, fontSize: 12 } },
    ]),
  ];
  s.addTable(trows, {
    x: 5.84, y: 1.40, w: 4.00,
    colW: [1.42, 2.58],
    border: { type: 'solid', color: BORDER, pt: 0.8 },
    margin: [3, 5, 3, 5],
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 6 — ПРОЕКТИРОВАНИЕ  (ER + API)
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Проектирование: база данных и API');

  diagramBox(s,
    'ER-ДИАГРАММА — нарисовать в draw.io/Figma\n\n' +
    'Таблицы и связи (линии со стрелками 1:N):\n\n' +
    'users\n' +
    '  id · github_id · username · email\n' +
    '  access_token · created_at\n' +
    '    ↓ 1:N\n' +
    'projects\n' +
    '  id · user_id · repo_name · repo_url\n' +
    '  deploy_mode · remote_host · language\n' +
    '  has_dockerfile · detected_port\n' +
    '    ↓ 1:N\n' +
    'deployments\n' +
    '  id · project_id · status · version\n' +
    '  commit_sha · url · auto_rollback\n' +
    '    ↓ 1:N\n' +
    'metrics\n' +
    '  id · project_id · cpu · memory\n' +
    '  request_rate · error_rate · latency_p95',
    0.32, 1.10, 5.32, 5.70
  );

  sectionLabel(s, 'REST API — ключевые маршруты', 5.84, 1.06, 4.00);

  const endpoints = [
    ['GET', '/auth/github/login',           'OAuth-вход'],
    ['GET', '/api/me',                       'Профиль'],
    ['GET', '/api/github/repos',             'Репозитории'],
    ['POST','/api/projects',                 'Создать проект'],
    ['POST','/api/projects/{id}/analyze',    'Анализ'],
    ['POST','/api/projects/{id}/deploy',     'Деплой'],
    ['GET', '/api/projects/{id}/metrics',    'Метрики'],
    ['GET', '/api/projects/{id}/logs',       'Логи'],
    ['POST','/deployments/{id}/rollback',    'Откат'],
  ];
  const arows = [
    thRow(['Метод', 'Маршрут', 'Действие']),
    ...endpoints.map(([m, r, d], i) => [
      { text: m,  options: { bold: true, color: m === 'POST' ? '7C3AED' : '1D4ED8', fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 11, align: 'center' } },
      { text: r,  options: { color: DGRAY,  fill: { color: i%2===0?WHITE:LGRAY }, fontFace: 'Courier New', fontSize: 10 } },
      { text: d,  options: { color: DGRAY,  fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 11 } },
    ]),
  ];
  s.addTable(arows, {
    x: 5.84, y: 1.40, w: 4.00,
    colW: [0.70, 2.00, 1.30],
    border: { type: 'solid', color: BORDER, pt: 0.7 },
    margin: [2, 4, 2, 4],
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 7 — ЖИЗНЕННЫЙ ЦИКЛ И МОДЕЛИ ДАННЫХ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Жизненный цикл релиза и модели данных');

  diagramBox(s,
    'ДИАГРАММА ЖИЗНЕННОГО ЦИКЛА — нарисовать горизонтальную схему\n\n' +
    '[Подключение репозитория]\n' +
    '   ↓\n' +
    '[Анализ: язык · порт · Dockerfile]\n' +
    '   ↓\n' +
    '[Настройка цели: local_k8s или remote_ssh]\n' +
    '   ↓\n' +
    '[Деплой]  →  pending  →  running / failed\n' +
    '   ↓\n' +
    '[Мониторинг: окно 5 мин, интервал 30 сек]\n' +
    '   ↙              ↘\n' +
    '[healthy]     [деградация → auto_rollback]\n\n' +
    'Цвета статусов: зелёный=healthy, красный=failed,\n' +
    'жёлтый=pending, фиолетовый=rolling_back',
    0.32, 1.10, 5.32, 5.70
  );

  sectionLabel(s, 'Ключевые структуры данных (Go)', 5.84, 1.06, 4.00);

  const structs = [
    { t: 'Project',        f: 'id · repo_name · deploy_mode\nremote_host · language\nhas_dockerfile · detected_port' },
    { t: 'Deployment',     f: 'id · project_id · status\nversion · commit_sha · url\nauto_rollback · rollback_reason' },
    { t: 'AnalysisResult', f: 'language · project_type\nport · has_dockerfile\nentrypoint · app_dir' },
  ];
  structs.forEach((st, i) => {
    const y = 1.40 + i * 1.72;
    s.addShape(pptx.ShapeType.roundRect, {
      x: 5.84, y, w: 4.00, h: 1.58,
      fill: { color: i % 2 === 0 ? BRAND_L : WHITE },
      line: { color: BORDER, width: 1 }, rectRadius: 0.08,
    });
    s.addText(st.t, {
      x: 6.02, y: y + 0.10, w: 3.64, h: 0.32,
      fontFace: FONT, fontSize: 14, bold: true, color: BLACK, margin: 0,
    });
    s.addShape(pptx.ShapeType.rect, {
      x: 6.02, y: y + 0.44, w: 3.64, h: 0.02,
      fill: { color: BRAND }, line: { color: BRAND, width: 0 },
    });
    s.addText(st.f, {
      x: 6.02, y: y + 0.52, w: 3.64, h: 0.98,
      fontFace: 'Courier New', fontSize: 12, color: DGRAY,
      valign: 'top', margin: 0, lineSpacing: 18,
    });
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 8 — ОСНОВНОЙ ФУНКЦИОНАЛ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Основной функционал системы');

  const features = [
    ['github.svg',   'Авторизация',           'Вход через GitHub OAuth 2.0; JWT в HttpOnly-cookie; токен зашифрован AES-256'],
    ['repo.svg',     'Управление проектами',  'Подключение репозитория, просмотр файлов, настройка окружения и цели деплоя'],
    ['analyze.svg',  'Анализ репозитория',    'Автоопределение языка (Node.js, Go, Python, Java, PHP), порта и наличия Dockerfile'],
    ['deploy.svg',   'Деплой',               'Локальный (Docker) и удалённый (SSH: clone → build → docker run); прогресс в реальном времени'],
    ['cpu.svg',      'Мониторинг и метрики',  'CPU, память, RPS, error rate, p95 latency, рестарты — через Prometheus + Grafana'],
    ['rollback.svg', 'Управление откатами',   'Ручной rollback по ID релиза и авто-откат при превышении порогов деградации'],
  ];

  const cols = [0.32, 5.08];
  const rowH = 1.52;
  features.forEach(([icon, title, desc], i) => {
    featureCard(s, icon, title, desc, cols[i < 3 ? 0 : 1], 1.05 + (i % 3) * rowH, 4.54, 1.38);
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 9 — ИНТЕРФЕЙС
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Интерфейс системы Deploify');

  s.addImage({ path: SCREE, x: 0.32, y: 1.10, w: 9.36, h: 5.28 });

  s.addText(
    'Рис. — Панель управления: статус проекта, метрики (CPU, память, запросы, ошибки), история релизов',
    {
      x: 0.32, y: 6.44, w: 9.36, h: 0.32,
      fontFace: FONT, fontSize: 12, italic: true, color: MGRAY,
      align: 'center', margin: 0,
    }
  );
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 10 — ТЕСТИРОВАНИЕ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Тестирование системы');

  const tests = [
    ['1', 'Авторизация через GitHub',       'OAuth-поток, получение списка репозиториев'],
    ['2', 'Ошибка доступа к репозиторию',   'Нет прав → корректное сообщение без сбоя'],
    ['3', 'Анализ проекта',                 'Определение языка, порта, наличия Dockerfile'],
    ['4', 'Деплой — локальный режим',       'Сборка и запуск контейнера, отображение статуса'],
    ['5', 'Деплой по SSH',                  'Подключение к серверу, clone, docker build/run'],
    ['6', 'Мониторинг метрик',              'CPU, память, ошибки отображаются корректно'],
    ['7', 'Автоматический rollback',        'Симуляция деградации → авто-откат фиксируется'],
    ['8', 'Ручной rollback',                'Выбор релиза из интерфейса → откат выполнен'],
  ];

  const PASS = '059669';
  const trows = [
    thRow(['№', 'Сценарий', 'Проверяемое условие', 'Результат']),
    ...tests.map(([n, sc, cond], i) => [
      { text: n,    options: { color: DGRAY, fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 13, align: 'center' } },
      { text: sc,   options: { bold: true, color: BLACK, fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 13 } },
      { text: cond, options: { color: DGRAY, fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 13 } },
      { text: 'Пройден', options: { bold: true, color: PASS, fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 13, align: 'center' } },
    ]),
  ];

  s.addTable(trows, {
    x: 0.32, y: 1.10, w: 9.36,
    colW: [0.42, 2.66, 4.50, 1.78],
    border: { type: 'solid', color: BORDER, pt: 0.8 },
    margin: [3, 5, 3, 5],
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 11 — ЭКОНОМИКА
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Экономическая оценка разработки');

  sectionLabel(s, 'Структура затрат', 0.32, 1.05, 5.42);

  const costs = [
    ['ФОТ (3 мес. × 40 000 ₽)',      '120 000 ₽'],
    ['Страховые начисления (30%)',    ' 36 000 ₽'],
    ['Хостинг (система работает локально)', '0 ₽'],
    ['Домен',                         '0 ₽'],
    ['Лицензии (open source стек)',   '0 ₽'],
  ];
  const total = [['ИТОГО', '156 000 ₽']];

  const crows = [
    thRow(['Статья затрат', 'Сумма']),
    ...costs.map(([a, b], i) => [
      { text: a, options: { color: DGRAY, fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 13 } },
      { text: b, options: { color: DGRAY, fill: { color: i%2===0?WHITE:LGRAY }, fontFace: FONT, fontSize: 13, align: 'right' } },
    ]),
    [
      { text: 'ИТОГО', options: { bold: true, color: BLACK, fill: { color: BRAND_L }, fontFace: FONT, fontSize: 14 } },
      { text: '156 000 ₽', options: { bold: true, color: BLACK, fill: { color: BRAND_L }, fontFace: FONT, fontSize: 14, align: 'right' } },
    ],
  ];
  s.addTable(crows, {
    x: 0.32, y: 1.38, w: 5.42,
    colW: [3.72, 1.70],
    border: { type: 'solid', color: BORDER, pt: 0.8 },
    margin: [4, 6, 4, 6],
  });

  // Эффект
  sectionLabel(s, 'Экономический эффект', 6.00, 1.05, 3.76);

  const effects = [
    ['server.svg',   'Нулевые затраты на хостинг',    'Система работает локально на Docker Compose — ежемесячных расходов нет'],
    ['clock.svg',    'Экономия времени на деплой',     'Ручной деплой ≈ 30–60 мин; с Deploify < 5 мин'],
    ['rollback.svg', 'Снижение числа инцидентов',      'Автооткат предотвращает длительные простои при ошибочных релизах'],
    ['check.svg',    'Применимость в учебных проектах','Используется без дополнительных затрат на инфраструктуру'],
  ];
  effects.forEach(([icon, title, desc], i) => {
    const y = 1.38 + i * 1.32;
    s.addShape(pptx.ShapeType.roundRect, {
      x: 6.00, y, w: 3.76, h: 1.18,
      fill: { color: i % 2 === 0 ? WHITE : BRAND_L },
      line: { color: BORDER, width: 1 }, rectRadius: 0.08,
    });
    s.addImage({ path: ic(icon), x: 6.15, y: y + 0.10, w: 0.38, h: 0.38 });
    s.addText(title, {
      x: 6.65, y: y + 0.08, w: 2.96, h: 0.34,
      fontFace: FONT, fontSize: 13, bold: true, color: BLACK, margin: 0, valign: 'middle',
    });
    s.addText(desc, {
      x: 6.15, y: y + 0.50, w: 3.46, h: 0.62,
      fontFace: FONT, fontSize: 12, color: DGRAY, valign: 'top', margin: 0, lineSpacing: 17,
    });
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 12 — ЗАКЛЮЧЕНИЕ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  slideTitle(s, 'Заключение');

  const results = [
    ['check.svg', 'Анализ предметной области', 'Проведён анализ CI/CD-подходов и 5 аналогов; сформулированы функциональные и нефункциональные требования'],
    ['code.svg',  'Проектирование',            'Спроектированы архитектура, ER-модель, REST API (9 групп маршрутов) и пользовательский интерфейс'],
    ['deploy.svg','Реализация',                'Создана система с 40 серверными модулями Go и SPA на React; поддерживаются 2 режима деплоя'],
    ['cpu.svg',   'Мониторинг и откат',        'Интегрированы Prometheus и Grafana; реализован автооткат при превышении порогов ошибок, латентности, рестартов'],
    ['analyze.svg','Тестирование',             '8 сценариев протестированы; все пройдены успешно; подтверждена устойчивость к ошибочным ситуациям'],
    ['server.svg','Экономика',                 'Стоимость разработки — 156 000 ₽; хостинг не требуется — локальный запуск через Docker Compose'],
  ];

  results.forEach(([icon, ttl, desc], i) => {
    const y = 1.08 + i * 0.88;
    s.addShape(pptx.ShapeType.roundRect, {
      x: 0.32, y, w: 9.36, h: 0.78,
      fill: { color: i % 2 === 0 ? WHITE : BRAND_L },
      line: { color: BORDER, width: 1 }, rectRadius: 0.07,
    });
    s.addImage({ path: ic(icon), x: 0.46, y: y + 0.18, w: 0.38, h: 0.38 });
    s.addText(ttl, {
      x: 0.98, y: y + 0.12, w: 2.20, h: 0.52,
      fontFace: FONT, fontSize: 14, bold: true, color: BLACK, valign: 'middle', margin: 0,
    });
    s.addShape(pptx.ShapeType.rect, {
      x: 3.22, y: y + 0.12, w: 0.025, h: 0.52,
      fill: { color: BORDER }, line: { color: BORDER, width: 0 },
    });
    s.addText(desc, {
      x: 3.36, y: y + 0.08, w: 6.20, h: 0.62,
      fontFace: FONT, fontSize: 13, color: DGRAY, valign: 'middle', margin: 0, lineSpacing: 18,
    });
  });
}

// ════════════════════════════════════════════════════════
//  СЛАЙД 13 — ФИНАЛЬНЫЙ
// ════════════════════════════════════════════════════════
{
  const s = newSlide();
  addLogo(s);

  s.addShape(pptx.ShapeType.rect, {
    x: 0, y: 0, w: 10, h: 1.62,
    fill: { color: '111827' }, line: { color: '111827', width: 0 },
  });
  s.addShape(pptx.ShapeType.rect, {
    x: 0, y: 1.62, w: 10, h: 0.045,
    fill: { color: BRAND }, line: { color: BRAND, width: 0 },
  });
  s.addText(
    'МИНИСТЕРСТВО ОБРАЗОВАНИЯ КАЛИНИНГРАДСКОЙ ОБЛАСТИ\n' +
    'ГБУ КО ПОО «Колледж информационных технологий и строительства» (КИТиС)',
    {
      x: 0.35, y: 0.08, w: 8.4, h: 1.47,
      fontFace: FONT, fontSize: 13, bold: true, color: WHITE,
      align: 'center', valign: 'middle', margin: 0, lineSpacing: 21,
    }
  );

  s.addText('Спасибо за внимание!', {
    x: 0.5, y: 2.20, w: 9.0, h: 0.85,
    fontFace: FONT, fontSize: 40, bold: true, color: BLACK,
    align: 'center', valign: 'middle', margin: 0,
  });

  s.addShape(pptx.ShapeType.rect, {
    x: 3.5, y: 3.22, w: 3.0, h: 0.04,
    fill: { color: BRAND }, line: { color: BRAND, width: 0 },
  });

  s.addText(
    '«Разработка системы автоматизированного\nдеплоя и мониторинга веб-приложений Deploify»',
    {
      x: 0.5, y: 3.38, w: 9.0, h: 1.15,
      fontFace: FONT, fontSize: 20, color: DGRAY,
      align: 'center', valign: 'middle', margin: 0, lineSpacing: 28,
    }
  );

  s.addText(
    [
      { text: 'Руководитель ВКР:  ', options: { bold: true, color: DGRAY } },
      { text: 'Большакова-Стрекалова А.В.\n', options: { color: BLACK } },
      { text: 'Выполнил(а) студент(ка) 4 курса, группы ИСп22-1:  ', options: { bold: true, color: DGRAY } },
      { text: '[ФИО]', options: { color: BLACK } },
    ],
    {
      x: 0.5, y: 4.66, w: 9.0, h: 0.90,
      fontFace: FONT, fontSize: 16, align: 'center', lineSpacing: 26, margin: 0,
    }
  );

  s.addText('Калининград  2026', {
    x: 0.5, y: 6.90, w: 9.0, h: 0.36,
    fontFace: FONT, fontSize: 14, color: MGRAY, align: 'center', margin: 0,
  });
}

// ────────────────────────────────────────────────────────
await pptx.writeFile({ fileName: OUT });
console.log('✓  Создан файл:', OUT);
