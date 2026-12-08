const MONTHS_GENITIVE = [
  'января',
  'февраля',
  'марта',
  'апреля',
  'мая',
  'июня',
  'июля',
  'августа',
  'сентября',
  'октября',
  'ноября',
  'декабря',
]

const MONTHS_NOMINATIVE = [
  'Январь',
  'Февраль',
  'Март',
  'Апрель',
  'Май',
  'Июнь',
  'Июль',
  'Август',
  'Сентябрь',
  'Октябрь',
  'Ноябрь',
  'Декабрь',
]

const WEEKDAYS_SHORT = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']

export function todayISO(): string {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

export function monthOfDate(isoDate: string): string {
  return isoDate.slice(0, 7)
}

export function shiftDateISO(isoDate: string, deltaDays: number): string {
  const [y, m, d] = isoDate.split('-').map(Number)
  const dt = new Date(Date.UTC(y, m - 1, d + deltaDays))
  return dt.toISOString().slice(0, 10)
}

export function shiftMonthISO(monthStr: string, deltaMonths: number): string {
  const [y, m] = monthStr.split('-').map(Number)
  const dt = new Date(Date.UTC(y, m - 1 + deltaMonths, 1))
  return dt.toISOString().slice(0, 7)
}

export function formatReadableDate(isoDate: string): string {
  const [y, m, d] = isoDate.split('-').map(Number)
  if (!y || !m || !d) return isoDate
  return `${d} ${MONTHS_GENITIVE[m - 1]}`
}

export function formatFullDate(isoDate: string): string {
  const [y, m, d] = isoDate.split('-').map(Number)
  if (!y || !m || !d) return isoDate
  return `${d} ${MONTHS_GENITIVE[m - 1]} ${y}`
}

export function formatMonthTitle(monthStr: string): string {
  const [y, m] = monthStr.split('-').map(Number)
  if (!y || !m) return monthStr
  return `${MONTHS_NOMINATIVE[m - 1]} ${y}`
}

export function getWeekdayLabels(): string[] {
  return WEEKDAYS_SHORT
}

export interface CalendarCell {
  date: string
  day: number
  inCurrentMonth: boolean
}

export function buildMonthGrid(monthStr: string): CalendarCell[] {
  const [year, month] = monthStr.split('-').map(Number)
  const firstDay = new Date(Date.UTC(year, month - 1, 1))
  // Convert Sunday=0..Saturday=6 into Monday=0..Sunday=6
  const startOffset = (firstDay.getUTCDay() + 6) % 7
  const cells: CalendarCell[] = []

  const gridStart = new Date(Date.UTC(year, month - 1, 1 - startOffset))
  // 42 cells (6 rows x 7 cols) keeps tile height stable across months without jarring jumps.
  for (let i = 0; i < 42; i++) {
    const dt = new Date(gridStart.getTime() + i * 86400000)
    const iso = dt.toISOString().slice(0, 10)
    cells.push({
      date: iso,
      day: dt.getUTCDate(),
      inCurrentMonth: dt.getUTCMonth() === month - 1,
    })
  }
  return cells
}

export function formatRelativeTime(isoTimestamp: string): string {
  const ts = Date.parse(isoTimestamp)
  if (Number.isNaN(ts)) return ''
  const diffMin = Math.max(0, Math.round((Date.now() - ts) / 60000))
  if (diffMin < 1) return 'только что'
  if (diffMin < 60) return `${diffMin} мин назад`
  const diffH = Math.round(diffMin / 60)
  if (diffH < 24) return `${diffH} ч назад`
  const diffD = Math.round(diffH / 24)
  return `${diffD} дн назад`
}

export function formatShortTime(isoTimestamp: string): string {
  const dt = new Date(isoTimestamp)
  if (Number.isNaN(dt.getTime())) return ''
  return dt.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
}

export function pluralizeYears(age: number): string {
  const mod10 = age % 10
  const mod100 = age % 100
  if (mod10 === 1 && mod100 !== 11) return `${age} год`
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return `${age} года`
  return `${age} лет`
}

export function validateBirthDateClient(raw: string): string | null {
  const trimmed = raw.trim()
  if (!trimmed) return 'Укажите дату рождения'
  if (!/^\d{4}-\d{2}-\d{2}$/.test(trimmed)) return 'Используйте формат ГГГГ-ММ-ДД'
  const [y, m, d] = trimmed.split('-').map(Number)
  const dt = new Date(y, m - 1, d)
  if (dt.getFullYear() !== y || dt.getMonth() !== m - 1 || dt.getDate() !== d) {
    return 'Такой даты нет в календаре'
  }
  const now = new Date()
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  if (dt > today) return 'Дата рождения не может быть в будущем'
  if (y < 1900) return 'Год рождения должен быть не раньше 1900'
  return null
}

export function computeClientZodiacPreview(raw: string): { age: number; zodiacName: string; symbol: string } | null {
  if (validateBirthDateClient(raw) !== null) return null
  const [y, m, d] = raw.split('-').map(Number)
  const now = new Date()
  let age = now.getFullYear() - y
  if (now.getMonth() + 1 < m || (now.getMonth() + 1 === m && now.getDate() < d)) {
    age--
  }

  let zodiacName = 'Стрелец'
  let symbol = '♐'
  if ((m === 12 && d >= 22) || (m === 1 && d <= 19)) { zodiacName = 'Козерог'; symbol = '♑' }
  else if ((m === 1 && d >= 20) || (m === 2 && d <= 18)) { zodiacName = 'Водолей'; symbol = '♒' }
  else if ((m === 2 && d >= 19) || (m === 3 && d <= 20)) { zodiacName = 'Рыбы'; symbol = '♓' }
  else if ((m === 3 && d >= 21) || (m === 4 && d <= 19)) { zodiacName = 'Овен'; symbol = '♈' }
  else if ((m === 4 && d >= 20) || (m === 5 && d <= 20)) { zodiacName = 'Телец'; symbol = '♉' }
  else if ((m === 5 && d >= 21) || (m === 6 && d <= 20)) { zodiacName = 'Близнецы'; symbol = '♊' }
  else if ((m === 6 && d >= 21) || (m === 7 && d <= 22)) { zodiacName = 'Рак'; symbol = '♋' }
  else if ((m === 7 && d >= 23) || (m === 8 && d <= 22)) { zodiacName = 'Лев'; symbol = '♌' }
  else if ((m === 8 && d >= 23) || (m === 9 && d <= 22)) { zodiacName = 'Дева'; symbol = '♍' }
  else if ((m === 9 && d >= 23) || (m === 10 && d <= 22)) { zodiacName = 'Весы'; symbol = '♎' }
  else if ((m === 10 && d >= 23) || (m === 11 && d <= 21)) { zodiacName = 'Скорпион'; symbol = '♏' }

  return { age, zodiacName, symbol }
}

export function pluralize(n: number, one: string, few: string, many: string): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few
  return many
}

export function formatDateTime(isoTimestamp: string): string {
  const dt = new Date(isoTimestamp)
  if (Number.isNaN(dt.getTime())) return ''
  return dt.toLocaleString('ru-RU', {
    day: 'numeric',
    month: 'long',
    hour: '2-digit',
    minute: '2-digit',
  })
}
