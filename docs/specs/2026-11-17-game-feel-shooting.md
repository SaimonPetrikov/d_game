# ТЗ. Часть 1: ощущение от игры (движение, стрельба, импакт, камера, звук)

Дата: 2026-11-17. Модуль `d_game`, Go 1.22, Ebiten v2.7.2.
Это первая из четырёх частей: 1) ощущение от игры, 2) визуал, 3) ИИ врагов, 4) миссии.

## 1. Цель и контекст

Топ-даун шутер в духе Hotline Miami (механики и неоновая атмосфера, без копирования арта). Сейчас стрельба и движение ощущаются «ватными». Пули летят 4 px/кадр и проверяют столкновения поосево, поэтому пролетают сквозь углы. Враг от попадания просто исчезает. Камера ползёт по 1 px/кадр, звука нет, рестарта нет.
Задача — сделать резкое управление и «сочное» попадание: инерцию тела, быстрые пули с трассером и проверкой лучом, две пушки, отдачу, hit-stop, отбрасывание и труп, кровь и искры, плавную камеру с тряской, звук и мгновенный рестарт по R. Архитектуру не меняем (gscene, `objects.State`, `resolve_collision`, `camera.Camera`, `game.Context`). Расширяем существующие паттерны.

## 2. Скоуп

**Входит:** общее «тело» (инерция, трение, импульс, скольжение по `solid`) для игрока, NPC и трупов. Пистолет и автомат, переключение на 1 и 2. Быстрые пули с трассером и проверкой отрезком. Отдача: откат спрайта, вспышка, толчок камеры, опциональный импульс. Белая вспышка врага, hit-stop, отбрасывание, труп. Кровь: частицы и постоянный слой. Искры и пыль от стен. Плавная камера с тряской. Пакет `sound` и 5 звуков. Рестарт по R. Все величины в `config/feel.go`.

**Не входит:** стрельба врагов и смерть игрока (часть 3); новый ИИ и оптимизация LOS-проверки NPC (часть 3); смещение камеры к курсору; гильзы; замедление на последнем враге; новый арт и палитра (часть 2, арт — через pixel-plugin/Aseprite); миссии (часть 4); шина событий `core/gsignal`; патроны, перезарядка, подбор и выброс оружия; лужа или мазок крови под трупом; HUD.

## 3. Согласованные архитектурные решения

| # | Решение | Где |
|---|---|---|
| A1 | Общее тело: структура `gobjects.Body` (параметры) и поле `Body` в `gobjects.Object`. Методы на `*gobjects.Object`. Скорость хранится в существующем `Object.Speed` (px/с) | `core/gobjects/body.go`, `object.go` |
| A2 | Hit-stop: поле `HitStopFrames int` в `game.Context`. `Game.Update` при `>0` уменьшает счётчик и не обновляет сцену (Draw идёт). Объекты дотягиваются через `State.HitStop *int` — так же, как `PlayerTile *int` | `core/game/context.go`, `init.go`, `objects/scene.go` |
| A3 | Новые поля `State`: `HitStop *int`, `Sound *sound.Bank`, `Blood *particles.BloodLayer` | `objects/scene.go` |
| A4 | Рестарт по R: `LevelController.Update` вызывает `game.ChangeScene(ctx, NewLevelController(ctx))`. `Init` пересоздаёт глобальный `sceneState`, `ctx.Space` и обнуляет `HitStopFrames` | `scenes/level_scene/level_controller.go` |

Производные решения D1–D9 одобрены пользователем 2026-11-18 (в том числе новый файл `core/resolve_collision/raycast.go`, удаление `squareCamera` и закомментированных `fragments.go`/`particle_creator.go`, перенос создания `ctx.Space` в `LevelController.Init`). Плюс решения по вопросам Q1–Q3 — раздел 15.
- D1. Пули не добавляются в `Space`. Сейчас они остаются в ячейках навсегда: утечка и замедление `Check`. Попадание ищем отрезком «прошлая → новая позиция» через `Space`-запрос и `CollidingLine.IntersectionPointsLine`.
- D2. Частицы — объекты сцены по образцу `Bullet` (generic `Init(*gscene.Scene[*C])`) в пакете `particles/`. Слой крови — `Graphics`, добавляется сразу после карты.
- D3. Белая вспышка — через `github.com/hajimehoshi/ebiten/v2/colorm` (`Scale(0,0,0,1)` + `Translate(1,1,1,0)`). Новый шейдер не нужен.
- D4. Звук только в WAV (`audio/wav`). `audio/vorbis` тянет `github.com/jfreymuth/oggvorbis`, поэтому `.ogg` конвертировать в `.wav`. В `go.mod` появится только `github.com/ebitengine/oto/v3 // indirect` — это транзитивная зависимость самого ebiten, хеш уже есть в `go.sum`.
- D5. `audio.Context` может быть только один на процесс (повторный `audio.NewContext` вызывает панику), а рестарт пересоздаёт уровень. Поэтому банк звуков создаётся один раз в `main()` (`sound.NewBank()`) и хранится в поле `game.Context.Sound`, рядом с `Input` и `Space`; `LevelController.Init` передаёт его в `State.Sound`. Глобального singleton нет (решение пользователя, Q2).
- D6. Шейдер стены компилируется один раз на процесс, а 3 маски грузятся один раз. Сейчас `NewWall` компилирует шейдер и читает маску для каждой из 180 стен, и рестарт так не будет мгновенным.
- D7. Порядок добавления в `LevelController.Init`: карта → слой крови → NPC → игрок. Так трупы рисуются под игроком (порядок Draw = порядок `AddGraphics`).
- D8. Логический экран 340×240 вынести в `config.ScreenWidth/ScreenHeight`. Сейчас `Layout` и `Constrain` используют 340, а `FollowTarget` — 320, поэтому игрок не центрирован.
- D9. В `maps/shaders/wall_damaged.go` первой строкой добавить `//go:build ignore`. Без этого `go build ./...` и `go test ./...` сейчас падают: Kage-файл компилируется как Go. Встраивание через `//go:embed` продолжает работать.

## 4. Требования и критерии приёмки

Обозначения: [Т] — проверяется unit-тестом, [Р] — ручной проверкой в игре. Таймеры считаются в кадрах (60 кадров = 1 с), скорости — в px/с, ускорения — в px/с², углы — в радианах.

### R0. Сборка
- AC-0.1 [Р] `go build ./...`, `go vet ./...` и `go test ./...` зелёные после каждого шага раздела 12.

### R1. Движение игрока (`objects/player.go`)
- Направление ввода `wish = (right−left, down−up).Unit()`, то есть диагональ нормализуется. Затем `Steer(wish, delta)` и `MoveAndSlide(delta, config.Solid)`.
- Разгон: `Speed` движется к `wish·MaxSpeed` с шагом `Accel·delta`. Без ввода — к нулю с шагом `Friction·delta`.
- Скольжение: оси обрабатываются раздельно, X затем Y. При упоре по оси объект прижимается вплотную, и компонента скорости обнуляется. Вторая ось продолжает движение.
- Спрайты (по 2 на оружие) грузятся один раз в `newPlayer`. В `Update` и `Draw` нет вызовов `utils.LoadImage`.
- Угол прицела считается в `Update`, а не в `Draw`, через `Cam.ScreenToWorld(cursor)` без учёта тряски. `Draw` только читает угол.
- Удалить `squareCamera` и `fmt.Println(p.TileId)`.
- AC-1.1 [Т] От покоя до `MaxSpeed` ровно за `ceil(MaxSpeed/(Accel·dt))` кадров (при дефолтах 5). Остановка — за `ceil(MaxSpeed/(Friction·dt))` кадров (при дефолтах 4). Знак скорости при торможении не меняется.
- AC-1.2 [Т] При диагональном вводе `|Speed| ≤ MaxSpeed + 1e-6`.
- AC-1.3 [Т] При движении в стену по диагонали объект останавливается вплотную к стене (`Right() == wall.X ± 1e-6`), `Speed.X == 0`, а Y продолжает меняться.
- AC-1.4 [Т] При скорости 3000 px/с объект не проходит сквозь стену 16 px.
- AC-1.5 [Р] Персонаж стартует и останавливается почти мгновенно, по диагонали не быстрее, вдоль стен скользит без залипания.
- AC-1.6 [Р] `grep -n LoadImage objects/player.go` находит вызовы только в `newPlayer`.

### R2. Оружие (`objects/weapon.go`, `objects/player.go`, `controls/*`)
- Два оружия с параметрами `config.Feel.Pistol` и `config.Feel.MachineGun`. Спрайты: `assets/player/Handgun1/2.png` и `MachineGun1/2.png`; в `*2` вспышка уже нарисована.
- Пистолет — полуавтомат: выстрел по фронту нажатия. Фронт определяется самим игроком: `pressed && !triggerHeld`, на основе `ActionIsPressed`, а не `ActionIsJustPressed` (подробнее в разделе 14). Автомат стреляет при зажатой кнопке. У обоих выстрел возможен только при `cooldown == 0`. После выстрела `cooldown = FireInterval`; он уменьшается на 1 в каждом кадре.
- Разброс: угол выстрела `aim + r·spread`, где `r` равномерно в [−1, 1]. После выстрела `spread = min(spread + SpreadPerShot, SpreadMax)`. В кадрах, когда кнопка огня не зажата, `spread = max(spread − SpreadRecovery·dt, SpreadMin)`. У пистолета по умолчанию `SpreadPerShot = 0`.
- Переключение: новые действия `ActionWeapon1` (клавиша 1) и `ActionWeapon2` (клавиша 2). При переключении `spread = SpreadMin` нового оружия, `cooldown` сохраняется (переключением нельзя обойти темп).
- AC-2.1 [Т] Таблица `canFire`: авто или полуавто × нажато, фронт нажатия или отпущено × `cooldown` 0 или больше 0.
- AC-2.2 [Т] Разброс растёт до `SpreadMax` и не выше. Восстанавливается до `SpreadMin` и не ниже. `shotAngle` при r = −1, 0, 1 даёт `aim∓spread` и `aim`.
- AC-2.3 [Р] Зажатый ЛКМ с пистолетом даёт ровно один выстрел. С автоматом — очередь с темпом `60/FireInterval` выстрелов в секунду. Длинная очередь заметно «расползается», после отпускания кнопки разброс сужается.
- AC-2.4 [Р] Клавиши 1 и 2 меняют спрайт и поведение. Ctrl не требуется.

### R3. Пуля и трассер (`objects/bullet.go`, `core/resolve_collision/raycast.go`)
- Пуля создаётся в центре стрелка. Первый шаг длиной `MuzzleOffset + speed·dt`, дальше по `speed·dt`. Так ствол, «торчащий» в стене, не стреляет сквозь неё.
- Каждый кадр строится отрезок `from → to`. Кандидаты: объекты `solid` из ячеек, покрывающих AABB отрезка (`Space.ObjectsAlongSegment`), и **живые** NPC из `State.NpcLst`. Для каждого полигона вызывается `SegmentPolygonHit`, берётся минимальная `Dist`. Если `from` внутри полигона — попадание в `from`.
- При попадании голова пули ставится в точку удара, и в этом кадре трассер дорисовывается до неё. На следующем `Update` пуля удаляется.
- Пуля удаляется, если её ячейка вне `Space` или `frames > Bullet.MaxFrames`.
- Трассер рисуется через `ebiten/v2/vector.StrokeLine`. Сначала «свечение» (`GlowWidth`, `GlowColor`), поверх ядро (`TracerWidth`, `TracerColor`). Длина `TracerLength`, хвост не заходит ближе `MuzzleOffset` к центру стрелка. Пока голова внутри ствола, трассер не рисуется.
- Пуля не встраивает `resolve_collision.Object` и не добавляется в `Space`.
- AC-3.1 [Т] `SegmentPolygonHit`: перпендикулярное попадание в прямоугольник 16×16 даёт точку на грани ±0.5 px, нормаль направлена навстречу, `Dist` верна. Промах. Отрезок, кончающийся до грани. Диагональ через угол. Старт внутри. Цель 8×8, целиком пересечённая за шаг 15 px. Шаг 36 px сквозь стену 16 px.
- AC-3.2 [Т] При NPC перед стеной на одном отрезке выбирается NPC, а при стене перед NPC — стена.
- AC-3.3 [Т] `ObjectsAlongSegment` возвращает объекты нужных ячеек без дублей, в том числе для отрезка внутри одной ячейки. Не использовать `Space.CheckWorld`: при ширине меньше ячейки он проверяет 0 ячеек.
- AC-3.4 [Р] Под любым углом, включая выстрел в упор со стволом в стене, пуля не проходит сквозь стены и NPC. Трассер короткий и яркий, доходит до точки удара.

### R4. Отдача (`objects/player.go`, `camera/camera.go`)
- После выстрела `recoilFrames = RecoilFrames`. Смещение спрайта в `Draw` равно `−dir · RecoilKick · recoilFrames/RecoilFrames`.
- Вспышка: `MuzzleFlashFrames` кадров рисуется спрайт `*2` текущего оружия.
- Камера: `Cam.Shake(−dir.X, −dir.Y, ShakeAmp, ShakeJitter, ShakeFrames)` — вид смещается против выстрела.
- Импульс телу: `ApplyImpulse(−dir · PlayerImpulse)`, по умолчанию 0.
- AC-4.1 [Р] При выстреле вправо спрайт на 1–2 px откатывается влево на 2–3 кадра, у ствола 1–2 кадра видна вспышка. Изображение мира коротко дёргается и за `ShakeFrames` кадров возвращается.
- AC-4.2 [Р] Если `PlayerImpulse > 0`, стоящего игрока при выстреле слегка сносит назад.

### R5. Попадание во врага (`objects/npc.go`, `objects/bullet.go`)
- `Npc.TakeHit(dir, knockback)`: `health--`, `flashFrames = NpcFlashFrames`. При `health ≤ 0`:
  - `dead = true`;
  - тег `"enemy"` заменяется на `"corpse"`;
  - `Speed = 0`, затем `ApplyImpulse(dir·knockback)`;
  - `corpseAngle = atan2(dir) + CorpseAngleOffset`;
  - возвращается `true`.
  Повторный вызов на мёртвом — no-op, возвращает `false`.
- После `TakeHit` пуля:
  - запускает `Sound.Play(EnemyHit)`;
  - добавляет `particles.Burst` с параметрами `Feel.Blood` в точке удара, по углу пули;
  - при убийстве вызывает `State.RequestHitStop(Feel.Impact.HitStopKillFrames)`, где `max`, а не сумма.
- Мёртвый NPC в `Update`: только `ApplyFriction`, затем `MoveAndSlide(solid)` и `flashFrames--`. Когда скорость впервые стала нулевой — один раз `Sound.Play(BodyFall)`. Без LOS, без поиска пути. `IsDisposed()` всегда `false`, `IsDeleted` у NPC больше не используется.
- Живой NPC: выбор цели не меняется (LOS и A* — как сейчас). Перемещение — через тело: `Speed = (target − pos).Unit() · Npc.WalkSpeed`, затем `MoveAndSlide(solid)`. Угол взгляда `facing` считается в `Update`.
- `Draw`: при `flashFrames > 0` рисуется живой спрайт с углом `facing` белым силуэтом через `colorm`. Иначе — живой спрайт, а для трупа `policeman_dead.png` (20×20), повёрнутый на `corpseAngle` вокруг центра бокса. Оба спрайта грузятся в `newNpc`.
- AC-5.1 [Т] `TakeHit` на живом: `dead`, теги, `Speed == dir·knockback`, `flashFrames`. Повторный вызов не меняет состояние.
- AC-5.2 [Т] `RequestHitStop(3)`, затем `RequestHitStop(2)` дают `*HitStop == 3`. При `HitStop == nil` паники нет.
- AC-5.3 [Р] При убийстве враг вспыхивает белым, картинка замирает примерно на 3 кадра. Затем тело отлетает по направлению пули, скользит, тормозит, упирается в стены и остаётся лежать, повёрнутое по углу удара. Пули пролетают сквозь труп. Слышны попадание и, при остановке, падение тела.

### R6. Попадание в стену
- `TriggerChangeSprite(Feel.Impact.WallDamage)`, если `Sprite != nil` (шейдер повреждения сохраняется).
- `Burst(Feel.Sparks)` по углу `Reflect(dir, normal)` и `Burst(Feel.Dust)` по углу нормали.
- `Sound.Play(WallHit)`.
- AC-6.1 [Т] `Reflect((1,0), (−1,0)) == (−1,0)`, `Reflect((1,1)/√2, (0,−1)) == (1,−1)/√2`.
- AC-6.2 [Р] В точке удара — короткие яркие искры и медленная серая пыль, стена темнеет как сейчас.

### R7. Частицы и кровь (`particles/`)
- `particles.Burst[C]` — один объект сцены на всплеск, хранит слайс частиц. Частица: позиция, скорость (`angle ± Spread`, модуль в [SpeedMin, SpeedMax]), жизнь в [LifeMin, LifeMax] кадров, цвет из `Colors`. Каждый кадр — линейное трение `Friction`. При `Collide` частица проверяет ячейку `Space`: если там есть `solid`, она умирает (при `Stamp` — с отпечатком в этой точке, то есть на стене). Смерть по жизни или остановке — отпечаток на полу при `Stamp`. Объект удаляется, когда все частицы мертвы. `Draw` — прямоугольник `Size` px через `vector.DrawFilledRect` со смещением `Cam`; при `FadeOut` альфа затухает по остатку жизни (цвета premultiplied — масштабировать все 4 канала).
- `particles.BloodLayer` — offscreen `ebiten.Image` размером с карту (30·16 × 20·16 = 480×320). `Stamp` рисует прямоугольник `StampSize` px в мировых координатах; вне карты — игнор. `Draw` переносит слой со смещением `Cam`. Добавляется через `AddGraphics` сразу после `s.AddObject(levelMap)`, то есть под персонажами. Очищается только рестартом.
- Частицы зависят от `Stamper` (интерфейс), а не от `*BloodLayer` — для тестов.
- AC-7.1 [Т] С фейковым `Stamper` и без стен через `LifeMax+1` кадров `IsDisposed() == true`, число отпечатков равно числу частиц при `Stamp = true` и 0 при `Stamp = false`.
- AC-7.2 [Т] Всплеск в сторону стены: часть отпечатков лежит внутри ячейки стены, ни одна частица не «прошла» стену.
- AC-7.3 [Р] Брызги летят по направлению выстрела, пятна остаются на полу и стенах, рисуются под персонажами и трупами и исчезают только после рестарта.

### R8. Камера (`camera/camera.go`)
- `Cam.X/Cam.Y` остаются оффсетом для всех `Draw` и равны «база + тряска», с округлением до пикселя при `Camera.RoundToPixel`.
- База каждый `Update` приближается к цели: `base += (target − base)·FollowLerp`. При первом `FollowTarget` база сразу ставится в цель, без «подлёта» в начале уровня.
- `Constrain` запоминает границы и сразу ограничивает базу. `Update` повторно ограничивает базу после сглаживания и до добавления тряски, поэтому порядок вызова относительно `mapNode.Update` не важен.
- Тряска: `offset = −dir·A·k + rnd·J·k`, где `k = left/total`. Через `frames` вызовов `Update` смещение ровно 0. Новая тряска заменяет текущую, если её `amp` не меньше остаточной амплитуды текущей; иначе игнорируется.
- Во время hit-stop камера тоже стоит — это осознанно.
- AC-8.1 [Т] Сходимость к цели меньше 0.5 px за N кадров (N из формулы при дефолте). Первая цель применяется без подлёта.
- AC-8.2 [Т] `Shake(1,0,2,0,4)` даёт смещение оффсета по X (X − база, без округления) −2, −1.5, −1, −0.5, затем 0. Слабая тряска не перебивает сильную.
- AC-8.3 [Т] При цели за границей база после `Update` в пределах границ. `ScreenToWorld` не зависит от тряски.
- AC-8.4 [Р] Камера плавно догоняет игрока без ползания по 1 px, игрок центрирован по горизонтали.

### R9. Звук (`sound/`, `assets/sounds/`)
- `sound.NewBank()` вызывается один раз в `main()` и кладётся в `game.Context.Sound`. Он создаёт `audio.NewContext(44100)` и декодирует файлы один раз (`wav.DecodeWithSampleRate` → `io.ReadAll`). На каждый ID — кольцо из `Sound.Voices` плееров (`NewPlayerFromBytes`). `Play` берёт следующий плеер, делает `Rewind()`, затем `Play()`, громкость — `Master · громкость ID`. Если для ID есть несколько файлов, выбирается случайный.
- `Play` nil-safe. Отсутствующий или битый файл даёт один `log.Printf` и тишину для этого ID; игра не падает.
- Звуки и файлы: `PistolShot` → `pistol_shot.wav`, `MachineGunShot` → `machinegun_shot.wav`, `EnemyHit` → `enemy_hit.wav`, `BodyFall` → `body_fall.wav`, `WallHit` → `wall_hit.wav`. Допустимы вариации `*_2.wav`.
- Ассеты: только лицензия **CC0** (например Kenney — kenney.nl/assets, OpenGameArt с фильтром CC0). Формат WAV PCM 16-bit; `.ogg` конвертировать. Лицензию проверять на странице конкретного пака.
- `assets/sounds/CREDITS.md` — таблица «файл | источник (URL) | автор | лицензия | изменения (обрезка, конвертация, громкость)».
- AC-9.1 [Р] Все 5 звуков слышны в своих событиях. Очередь автомата не «рвётся» и не клиппует. Рестарт не вызывает паники `audio: context is already created`.
- AC-9.2 [Р] В `CREDITS.md` есть запись для каждого файла в `assets/sounds/`, и у всех лицензия CC0.
- AC-9.3 [Р] После удаления одного `.wav` игра запускается, в логе одно предупреждение.

### R10. Рестарт (`controls/*`, `scenes/level_scene/*`, `init.go`, `maps/wall.go`)
- `ActionRestart` = `input.KeyR` и `input.KeyGamepadBack`, без Ctrl.
- `LevelController.Update`: при `ActionIsJustPressed(ActionRestart)` вызывает `game.ChangeScene(c.ctx, NewLevelController(c.ctx))`.
- `LevelController.Init` первыми строками, до `s.AddObject(levelMap)`, потому что `tileNode.Init` сразу кладёт стены в `ctx.Space`:
  - `sceneState = &objects.State[LevelController]{}`;
  - `c.ctx.Space = resolve_collision.NewSpace(config.SpaceWidth, config.SpaceHigh, config.CellWidth, config.CellHigh)`;
  - `c.ctx.HitStopFrames = 0`.
  Создание `Space` из `main()` удалить.
- В `maps/wall.go` шейдер и маски кешируются на уровне пакета (D6).
- AC-10.1 [Р] Нажатие R в любой момент, кроме hit-stop, мгновенно возвращает уровень в исходное состояние: NPC живы и на старте, крови и трупов нет, камера на игроке. 20 рестартов подряд — без паники и без накопления объектов (отладочный счётчик или профайлер).
- AC-10.2 [Р] Ctrl+R тоже работает: `KeyR` не проверяет модификаторы.

### R11. Конфиг
- Все величины из разделов R1–R9 лежат в `config/feel.go`: `var Feel = FeelConfig{...}` (раздел 9). Литералы в коде запрещены, кроме размеров спрайтов. Объекты читают `config.Feel` в момент использования, а не копируют при создании (оружие хранит `*config.WeaponFeel`).
- AC-11.1 [Р] Изменение, например, `Feel.Pistol.BulletSpeed` или `Feel.Impact.HitStopKillFrames` и пересборка меняют поведение без правок в других файлах.

## 5. Контракты

```go
// core/game/context.go
type Context struct { /* ...существующие поля... */ HitStopFrames int; Sound *sound.Bank }
// Sound создаётся в main(): ctx.Sound = sound.NewBank() — один раз на процесс.
// ConsumeHitStopFrame: если HitStopFrames > 0 — уменьшает на 1 и возвращает true.
func (ctx *Context) ConsumeHitStopFrame() bool

// init.go — Game.Update
//   g.inputSystem.Update()
//   if g.ctx.ConsumeHitStopFrame() { return nil }
//   g.ctx.CurrentScene().UpdateWithDelta(config.UpdateWithDelta)
// Layout возвращает config.ScreenWidth, config.ScreenHeight.

// core/gobjects/body.go
type Body struct {
	MaxSpeed float64 // px/с — целевая скорость при полном вводе
	Accel    float64 // px/с² — разгон к целевой скорости
	Friction float64 // px/с² — торможение без ввода; скольжение трупа
}
// В gobjects.Object добавляется поле: Body Body
func MoveTowards(v, target resolve_collision.Vector, maxDelta float64) resolve_collision.Vector
func (o *Object) Steer(wishDir resolve_collision.Vector, delta float64)  // wishDir — единичный или нулевой
func (o *Object) ApplyFriction(delta float64)                            // |Speed| −= Friction·delta, не ниже 0, направление сохраняется
func (o *Object) ApplyImpulse(dv resolve_collision.Vector)               // Speed += dv, может превысить MaxSpeed
// MoveAndSlide: сдвиг на Speed·delta, оси X затем Y, подшаги ≤ CellWidth/2.
// По оси: cc := Check(d, 0, tags...). При столкновении сдвиг = самое ограничивающее значение ContactWithCell
// по всем cc.Cells (min при d>0, max при d<0), зажатое в [0, d] — внутрь стены нельзя, наружу можно.
// Компонента скорости обнуляется. В конце вызывается o.Object.Update() (resolve_collision, не gobjects.Object.Update).
func (o *Object) MoveAndSlide(delta float64, tags ...string) (hitX, hitY bool)

// core/resolve_collision/raycast.go
type SegmentHit struct {
	Point  Vector  // точка входа
	Normal Vector  // нормаль ребра, развёрнутая навстречу отрезку; при старте внутри — −dir
	Dist   float64 // расстояние от from
}
// Ближайшее пересечение from→to с рёбрами poly.Lines() через CollidingLine.IntersectionPointsLine;
// при poly.PointInside(from) — попадание в from.
func SegmentPolygonHit(from, to Vector, poly *ConvexPolygon) (SegmentHit, bool)
// Уникальные объекты с тегами из ячеек, покрывающих AABB отрезка (через CheckCells).
func (sp *Space) ObjectsAlongSegment(from, to Vector, tags ...string) []*Object
func Reflect(v, n Vector) Vector // v − 2(v·n)n, n — единичный

// camera/camera.go
type Camera struct {
	X, Y float64 // итоговый оффсет отрисовки (база + тряска); читают все Draw
	// неэкспортируемые: baseX, baseY, targetX, targetY, followed bool, границы, состояние тряски
}
func NewCamera(x, y float64) *Camera
func (c *Camera) FollowTarget(targetX, targetY, screenWidth, screenHeight float64) // сигнатура без изменений
func (c *Camera) Update()
func (c *Camera) Constrain(tilemapW, tilemapH, screenW, screenH float64)          // сигнатура без изменений, границы запоминаются
func (c *Camera) Shake(dirX, dirY, amp, jitter float64, frames int)                // dir — куда сдвигается ВИД
func (c *Camera) ScreenToWorld(sx, sy float64) (float64, float64)                 // без учёта тряски

// objects/scene.go
type State[C any] struct {
	// ...существующие поля...
	HitStop *int                  // = &ctx.HitStopFrames
	Sound   *sound.Bank           // = ctx.Sound
	Blood   *particles.BloodLayer // слой крови уровня
}
func (s *State[C]) RequestHitStop(frames int) // *HitStop = max(*HitStop, frames); nil-safe
func (s *State[C]) Effects() particles.Env   // {Cam, Space, Stamp}; Stamp = nil-интерфейс, если Blood == nil

// objects/weapon.go
type weaponID int
const (weaponPistol weaponID = iota; weaponMachineGun; weaponCount)
type weapon struct {
	feel    *config.WeaponFeel
	sprites [2]*ebiten.Image // 0 — покой, 1 — кадр выстрела (вспышка в спрайте)
	shot    sound.ID
}
func canFire(f config.WeaponFeel, cooldown int, pressed, justPressed bool) bool
func spreadAfterShot(f config.WeaponFeel, spread float64) float64
func recoverSpread(f config.WeaponFeel, spread, delta float64) float64
func shotAngle(aim, spread, r float64) float64 // r ∈ [−1, 1]

// objects/player.go — новые поля Player: weapons [weaponCount]weapon; current weaponID; cooldown int;
// spread float64; triggerHeld bool; recoilFrames, flashFrames int; angle считается в Update. squareCamera удалить.

// objects/bullet.go
type Bullet[C any] struct {
	center, dir, pos     Vector  // точка выстрела, единичное направление, голова трассера
	traveled, speed      float64 // путь от center; px/с
	pending, knockback   float64 // доп. путь первого шага (MuzzleOffset); импульс трупу
	frames               int
	hit, disposed        bool
	scene                *gscene.Scene[*C]
	state                *State[C]
}
func newBullet[C any](center Vector, angle float64, f *config.WeaponFeel, state *State[C]) *Bullet[C]
// FactoryObject.CreateBullet меняет сигнатуру на (center Vector, angle float64, f *config.WeaponFeel).

// objects/npc.go — новые поля: dead bool; flashFrames int; facing, corpseAngle float64; landed bool;
// spriteAlive, spriteDead *ebiten.Image. Поле speed удаляется (заменено на Body/config).
func (p *Npc[C]) IsDead() bool
func (p *Npc[C]) TakeHit(dir Vector, knockback float64) (killed bool)

// particles/
type Stamper interface{ Stamp(x, y, size float64, clr color.RGBA) }
type Env struct {
	Cam   *camera.Camera
	Space *resolve_collision.Space // nil — без столкновений
	Stamp Stamper                  // nil — без отпечатков
}
func NewBurst[C any](x, y, angle float64, p *config.ParticleFeel, env Env) *Burst[C]
func (b *Burst[C]) Init(s *gscene.Scene[*C]) // s.AddGraphics(b)
func (b *Burst[C]) Update(delta float64)
func (b *Burst[C]) Draw(screen *ebiten.Image)
func (b *Burst[C]) IsDisposed() bool
func NewBloodLayer(w, h int, cam *camera.Camera) *BloodLayer
func (l *BloodLayer) Stamp(x, y, size float64, clr color.RGBA)
func (l *BloodLayer) Draw(screen *ebiten.Image)
func (l *BloodLayer) IsDisposed() bool // false

// sound/sound.go
type ID int
const (PistolShot ID = iota; MachineGunShot; EnemyHit; BodyFall; WallHit; numIDs)
type Bank struct{ /* audio.Context, кольца плееров по ID */ }
func NewBank() *Bank     // вызывается один раз в main(); загрузка файлов один раз
func (b *Bank) Play(id ID) // nil-safe

// controls/actions.go: + ActionWeapon1, ActionWeapon2
// default_keymap.go: ActionWeapon1 {input.Key1}, ActionWeapon2 {input.Key2},
//                    ActionRestart {input.KeyR, input.KeyGamepadBack}
```

## 6. Поток данных

**Обычный кадр.** `Game.Update` → `input.Update` → `ConsumeHitStopFrame() == false` → `RootScene.UpdateWithDelta` → `LevelController.Update` (проверка R) → `mapNode.Update` (`Cam.Constrain`) → NPC → `Player.Update` → пули → всплески.

Порядок внутри `Player.Update`:
1. Прицел.
2. Переключение оружия.
3. `Steer`, затем `MoveAndSlide`.
4. Таймеры: `cooldown`, `recoilFrames`, `flashFrames`, восстановление разброса.
5. Выстрел, если `canFire`:
   - `newBullet` и `scene.AddObject`, без `AddToSpace`;
   - `cooldown`, `spreadAfterShot`, `recoil`, `flash`;
   - `Cam.Shake`, `Sound.Play`, `ApplyImpulse`.
6. `Cam.FollowTarget(центр игрока, ScreenWidth, ScreenHeight)`, затем `Cam.Update()`.
7. `TileId`.

Draw: тайлы → слой крови → NPC и трупы → игрок → пули и частицы (в порядке создания).

**Пуля.** `Bullet.Update`:
1. Если `hit` — `disposed = true` и выход.
2. `to = pos + dir·(speed·dt + pending)`.
3. Ближайшее попадание среди `ObjectsAlongSegment(solid)` и живых NPC.
4. Если попадания нет — `pos = to`, проверить выход за `Space` и `MaxFrames`.
5. Если есть попадание — `pos = Point`, `hit = true`, затем ветка R5 или R6.

Эффекты добавляются через `b.scene.AddObject(particles.NewBurst[C](..., b.state.Effects()))`.

**Убийство и hit-stop.** Кадр N: пуля → `TakeHit` → `RequestHitStop(3)`; Draw N показывает белый силуэт. Кадры N+1…N+3: `Game.Update` только уменьшает счётчик, Draw показывает тот же замерший кадр. Кадр N+4: труп начинает скользить, `flashFrames` уходит в 0.

**Рестарт.** R → `LevelController.Update` → `ChangeScene`, внутри новый `Init`: сброс `sceneState`, `Space`, `HitStopFrames`, затем карта, слой крови, NPC, игрок. Старая сцена дорабатывает текущий тик со своим `state`; это безвредно, потому что её объекты держат указатель на старый `State`. Со следующего `Draw` рисуется новая сцена.

## 7. Ошибки и граничные случаи

- Ствол в стене или NPC вплотную: первый отрезок идёт из центра стрелка, а `PointInside(from)` ловит старт внутри цели.
- Две пули за кадр в одного NPC: вторая видит `IsDead()` и летит дальше.
- Несколько убийств за кадр: hit-stop — `max`, а не сумма.
- Отрезок коллинеарен грани стены (`det = 0`): пересечения нет, пуля скользит вдоль грани до следующего препятствия. Это допустимо (раздел 14).
- Пуля вне карты или старше `MaxFrames` удаляется без эффектов.
- Частица крови вне карты (`Space.Cell == nil`) умирает без отпечатка. `BloodLayer.Stamp` вне границ — no-op.
- `State.Blood == nil` (тесты): `Effects().Stamp` — nil-интерфейс, а не обёрнутый nil-указатель.
- Звук: нет файла или ошибка декодирования — `log.Printf` один раз и тишина. `Bank == nil` — no-op.
- Шейдер стены не скомпилировался: `log.Printf`, стены рисуются без шейдера (ветка `Shader == nil` в `Wall.Draw` уже есть).
- Короткое нажатие R, 1, 2 или ЛКМ целиком внутри hit-stop (≤ 3 кадров) теряется. Зажатая ЛКМ срабатывает в первом размороженном кадре благодаря собственному фронту по `ActionIsPressed`.
- `MoveAndSlide` при старте внутри стены: внутрь двигаться нельзя, наружу можно, телепорта нет.

## 8. Конкурентность

Вся логика однопоточная, в `Update` и `Draw` игрового цикла ebiten. Общее состояние — `State` и `game.Context`, их читают и пишут только из игрового цикла. `sound.NewBank()` вызывается один раз из `main()` до запуска игры. Плееры `ebiten/audio` внутри работают в своих горутинах, но `Play()` и `Rewind()` вызываются только из `Update`. `context.Context` и таймауты не нужны. Кеши шейдера и масок в `maps` инициализируются лениво из игрового цикла, без мьютексов.

## 9. Конфигурация

Переменных окружения нет. В `config/config.go` добавить `ScreenWidth = 340`, `ScreenHeight = 240`. В `config/feel.go` — типы `FeelConfig`, `PlayerFeel`, `WeaponFeel`, `BulletFeel`, `NpcFeel`, `ImpactFeel`, `CameraFeel`, `ParticleFeel`, `SoundFeel` и `var Feel` с дефолтами ниже. Это стартовые значения для подбора «на ощупь».

| Ключ | Дефолт | Смысл |
|---|---|---|
| `Player.MaxSpeed / Accel / Friction` | 90 / 1200 / 1500 | px/с, px/с², px/с² |
| `Player.Hitbox` | 12 | сторона AABB игрока, px; спрайт центрируется на центре бокса (решение Q1) |
| `Player.MuzzleOffset` | 20 | px от центра до дула (спрайт 30×16, ось вращения в (8,8)) |
| `Pistol.Auto / FireInterval / BulletSpeed` | false / 8 / 900 | — / кадры / px/с |
| `Pistol.SpreadMin / Max / PerShot / Recovery` | 0.01 / 0.01 / 0 / 0 | рад, рад, рад, рад/с |
| `Pistol.RecoilKick / RecoilFrames / MuzzleFlashFrames` | 2 / 3 / 2 | px / кадры / кадры |
| `Pistol.ShakeAmp / ShakeJitter / ShakeFrames` | 2 / 0.5 / 6 | px / px / кадры |
| `Pistol.PlayerImpulse / Knockback` | 0 / 200 | px/с / px/с |
| `MachineGun.Auto / FireInterval / BulletSpeed` | true / 6 / 900 | 10 выстр./с |
| `MachineGun.SpreadMin / Max / PerShot / Recovery` | 0.02 / 0.18 / 0.02 / 0.5 | восстановление только при отпущенной кнопке |
| `MachineGun.RecoilKick / RecoilFrames / MuzzleFlashFrames` | 1 / 2 / 1 | |
| `MachineGun.ShakeAmp / ShakeJitter / ShakeFrames` | 1.5 / 0.5 / 4 | |
| `MachineGun.PlayerImpulse / Knockback` | 0 / 150 | |
| `Bullet.MaxFrames / TracerLength` | 90 / 12 | кадры / px |
| `Bullet.TracerWidth / GlowWidth` | 1 / 3 | px |
| `Bullet.TracerColor / GlowColor` | {255,240,180,255} / premult. {90,70,30,90} | |
| `Npc.WalkSpeed / CorpseFriction / CorpseAngleOffset` | 24 / 800 / 0 | px/с, px/с², рад (подогнать под ориентацию спрайта) |
| `Impact.HitStopKillFrames / NpcFlashFrames / WallDamage` | 3 / 1 / 0.1 | |
| `Camera.FollowLerp / RoundToPixel` | 0.15 / true | доля за кадр / округлять итоговый X/Y |
| `Blood` | Count 8–14, Spread 0.45, Speed 60–240, Friction 900, Life 8–24, Size 1, Collide+Stamp, StampSize 2, 3 оттенка тёмно-красного | |
| `Sparks` | Count 5–8, Spread 0.8, Speed 90–260, Friction 1200, Life 4–9, Size 1, FadeOut, белый, жёлтый, оранжевый | |
| `Dust` | Count 3–6, Spread 1.0, Speed 15–45, Friction 60, Life 14–28, Size 1, FadeOut, серые полупрозрачные | |
| `Sound.Master / Voices` | 0.8 / 4 | |
| `Sound.PistolShot / MachineGunShot / EnemyHit / BodyFall / WallHit` | 0.7 / 0.6 / 0.8 / 0.7 / 0.5 | громкость 0..1 |

Тип `ParticleFeel`: `CountMin, CountMax int; Spread, SpeedMin, SpeedMax, Friction float64; LifeMin, LifeMax int; Size float64; Colors []color.RGBA; FadeOut, Collide, Stamp bool; StampSize float64`.

## 10. Затрагиваемые файлы

| Файл | Статус | Что меняется |
|---|---|---|
| `init.go` | изменение | hit-stop в `Update`; `Layout` из `config`; удалить создание `ctx.Space`; `ctx.Sound = sound.NewBank()` |
| `config/config.go` | изменение | `ScreenWidth`, `ScreenHeight` |
| `config/feel.go` | **новый** | типы и `var Feel` |
| `controls/actions.go`, `controls/default_keymap.go` | изменение | `ActionWeapon1/2`; R без Ctrl |
| `core/game/context.go` | изменение | `HitStopFrames`, `ConsumeHitStopFrame`, `Sound *sound.Bank` |
| `core/gobjects/object.go` | изменение | поле `Body` |
| `core/gobjects/body.go` | **новый** | `Body`, `MoveTowards`, `Steer`, `ApplyFriction`, `ApplyImpulse`, `MoveAndSlide` |
| `core/resolve_collision/raycast.go` | **новый** | `SegmentHit`, `SegmentPolygonHit`, `ObjectsAlongSegment`, `Reflect` |
| `camera/camera.go` | изменение | база, тряска, границы, `Shake`, `ScreenToWorld` |
| `objects/scene.go` | изменение | поля `HitStop`, `Sound`, `Blood`; `RequestHitStop`, `Effects` |
| `objects/weapon.go` | **новый** | оружие и чистые функции темпа и разброса |
| `objects/player.go` | изменение | тело, оружие, отдача, спрайты один раз, прицел в `Update`, камера; удалить `squareCamera` и `Println` |
| `objects/bullet.go` | переписать | луч, трассер, эффекты попаданий; без `Space` и `Println` |
| `objects/npc.go` | изменение | `TakeHit`, состояние «мёртв», тело, `colorm`-вспышка, труп |
| `objects/object_creator.go` | изменение | сигнатура `CreateBullet` |
| `objects/fragments.go` | удалить (опционально) | полностью закомментирован; идеи перенесены в `particles` |
| `particles/particle_creator.go` | удалить или заменить | закомментирован |
| `particles/burst.go`, `particles/blood_layer.go` | **новые** | `Burst`, `Env`, `Stamper`, `BloodLayer` |
| `sound/sound.go` | **новый пакет** | `Bank`, `NewBank`, `Play`, ID |
| `assets/sounds/*.wav`, `assets/sounds/CREDITS.md` | **новые** | CC0-звуки и перечень источников |
| `scenes/level_scene/level_controller.go` | изменение | сброс в `Init`, R в `Update`, слой крови, `State.HitStop` и `Sound`, порядок NPC → игрок |
| `scenes/level_scene/map_node.go` | изменение | `Constrain(..., config.ScreenWidth, config.ScreenHeight)` |
| `maps/wall.go` | изменение | кеш шейдера и масок, лог ошибки компиляции |
| `maps/shaders/wall_damaged.go` | изменение | `//go:build ignore` первой строкой |
| `go.mod` / `go.sum` | изменение (`go mod tidy`) | `github.com/ebitengine/oto/v3 // indirect` |
| `*_test.go` | **новые** | раздел 13 |

Новые пакеты обоснованы так. `sound` — по требованию (изолирует `ebiten/audio`). `particles` уже существует. Новых внешних зависимостей нет.

## 11. Изменения БД

БД в проекте нет — не затрагивается.

## 12. Порядок реализации

Каждый шаг завершается командами `go build ./... && go vet ./... && go test ./...` и указанной ручной проверкой.

0. **Базовая сборка и страховка NPC.** `//go:build ignore` в `wall_damaged.go`. В `objects/npc.go` (`Update` и `updateTargetTile`): при `len(path) < 2` NPC стоит на месте и не обращается к `path[1]` (решение Q3; больше в ИИ ничего не менять). Проверка: сборка и тесты зелёные, стены в игре темнеют от попаданий как раньше, NPC, дошедший до игрока, не роняет игру.
1. **Конфиг и управление.** `config/feel.go`, `ScreenWidth/ScreenHeight` (в `Layout`, `FollowTarget`, `Constrain`), `ActionWeapon1/2`, R без Ctrl. Проверка: игра запускается без изменений поведения.
2. **Тело.** `core/gobjects/body.go` и тесты AC-1.1…1.4. Движение игрока через `Steer` и `MoveAndSlide`, спрайты один раз, удалить `Println`. Проверка: AC-1.5, AC-1.6.
3. **Камера.** Новый `camera.go` и тесты AC-8.x. Игрок использует `ScreenToWorld` и плавное следование, `squareCamera` удалить. Проверка: AC-8.4.
4. **Рестарт.** `LevelController.Update/Init`, перенос `Space`, кеш шейдера и масок в `maps/wall.go`. Проверка: AC-10.x (пока без крови и трупов — NPC на старте).
5. **Hit-stop.** `Context.HitStopFrames`, `ConsumeHitStopFrame`, `Game.Update`, `State.HitStop`, `RequestHitStop` и тесты AC-5.2. Временная проверка: вызвать `RequestHitStop(30)` по выстрелу — картинка замирает на полсекунды. После проверки вызов убрать.
6. **Луч.** `raycast.go` и тесты AC-3.1…3.3, AC-6.1.
7. **Пули и оружие.** Новый `Bullet` (без `Space`), трассер, `weapon.go` и тесты AC-2.1…2.2, переключение 1/2, отдача, вспышка, `Shake`. На этом шаге NPC при попадании просто помечается мёртвым через `TakeHit` без визуала. Проверка: AC-2.3, AC-2.4, AC-3.4, AC-4.x.
8. **Смерть NPC.** `TakeHit`, тело живого и мёртвого NPC, `colorm`-вспышка, спрайт трупа, смена тегов, hit-stop на убийстве, порядок NPC → игрок в `Init`, тест AC-5.1. Проверка: AC-5.3 (без звука и крови).
9. **Частицы.** `particles/burst.go`, `blood_layer.go`, тесты AC-7.1…7.2; кровь при попадании, искры и пыль от стен; `State.Blood` и `Effects()`. Удалить закомментированные `fragments.go` и `particle_creator.go`. Проверка: AC-6.2, AC-7.3.
10. **Звук.** Пакет `sound`, `ctx.Sound = sound.NewBank()` в `main()`, `State.Sound = ctx.Sound` в `LevelController.Init`, подбор CC0-ассетов, `CREDITS.md`, вызовы `Play` в 5 местах, `go mod tidy`. Проверка: AC-9.x.
11. **Финал.** Пройти все AC; убедиться, что в коде нет литералов «ощущения» вне `config/feel.go` (AC-11.1) и отладочных `fmt.Println` в затронутых файлах.

## 13. План тестирования

Unit-тесты без рендера: `ebiten.NewImage`, `LoadImage` и `audio` в тестах не вызывать. Изображения и звук создаются только в конструкторах, которые тесты не используют.

| Пакет и файл | Что покрыть (табличные тесты) |
|---|---|
| `core/gobjects/body_test.go` | `MoveTowards` (догон, перелёт, нулевой шаг); `Steer` — кадры до `MaxSpeed`, диагональ ≤ `MaxSpeed`, торможение без смены знака; `ApplyFriction` до нуля; `MoveAndSlide` на реальном `resolve_collision.Space` со стенами-`solid`: упор вплотную, скольжение по второй оси, угол, 3000 px/с без туннелирования, старт внутри стены |
| `core/resolve_collision/raycast_test.go` | `SegmentPolygonHit` (кейсы AC-3.1, допуск 0.5 px из-за «+1» в `IntersectionPointsLine`), выбор ближайшего из нескольких полигонов, `ObjectsAlongSegment` (дубли, одна ячейка, отрезок через 3 ячейки), `Reflect` |
| `objects/weapon_test.go` | `canFire` (8 комбинаций), `spreadAfterShot` и `recoverSpread` (границы), `shotAngle` |
| `objects/scene_test.go` | `RequestHitStop` (max, nil) |
| `objects/npc_test.go` | `TakeHit` на `Npc`, собранном литералом с `gameObject` в тестовом `Space` (без A* и спрайтов) |
| `core/game/context_test.go` | `ConsumeHitStopFrame`: 3 → true, true, true, false |
| `camera/camera_test.go` | следование и снап, тряска (последовательность и приоритет), границы после `Update`, `ScreenToWorld` без тряски |
| `particles/burst_test.go` | фейковый `Stamper`: удаление по жизни, число отпечатков, стена в `Space` |

Интеграционные проверки — ручные, по AC с меткой [Р] в игре: стрельба под разными углами и в упор, убийство обоих NPC, 20 рестартов, звук. Отдельного интеграционного теста для `Bullet.Update` не требуется: его логика сводится к протестированным `SegmentPolygonHit`, `ObjectsAlongSegment` и `TakeHit`.

## 14. Риски

- **Точность `IntersectionPointsLine`.** В формуле есть «+1» в числителе («магия» resolv для углов) и строгие границы (0, 1). Это даёт погрешность порядка `1/det`: на коротких скользящих отрезках — доли пикселя. Коллинеарный отрезок не пересекается с гранью. Тесты AC-3.1 обязательны. Если они покажут промахи, `SegmentPolygonHit` внутри переводится на slab-тест «отрезок против AABB» без изменения сигнатуры (все стены и NPC — AABB).
- **Hit-stop «съедает» `JustPressed`.** `inpututil` считает фронт по тику ebiten. Для пистолета это решено собственным фронтом; короткие нажатия R, 1 и 2 во время заморозки теряются (≤ 3 кадров).
- **Округление камеры.** При `RoundToPixel = true` спрайт игрока на дробных координатах может дрожать на 1 px относительно экрана. При `false` возможны швы между тайлами. Выбор — параметром на шаге 3.
- **`ChangeScene` изнутри `Update`.** Старая сцена завершает текущий тик. Это безвредно, пока объекты держат свой `state`, а не глобальный `sceneState`. Глобальный `sceneState` читают только `mapNode` и `tileNode` уровня — у новой сцены он новый.
- **Известный краш ИИ, не связанный с частью 1.** Когда NPC и игрок на одном тайле, `astar.Path` возвращает путь длины 1, и `p.path[p.indexTargetTile]` в `npc.go` паникует (index out of range). Закрывается однострочной защитой на шаге 0 (решение Q3).
- **Нагрузка.** Автомат даёт 10 выстрелов/с, примерно по 20 частиц на попадание. Это сотни прямоугольников за кадр — в пределах батчинга ebiten. LOS-проверка NPC по всем тайлам остаётся (часть 3).
- **Визуальные мелочи.** Бокс трупа 8×8 при спрайте 20×20: у стены спрайт заходит на неё до 6 px. Ориентация спрайта трупа неизвестна — подгоняется `CorpseAngleOffset`.
- **`go.mod`.** Появится строка `github.com/ebitengine/oto/v3 // indirect`. Это неизбежно при любом использовании `ebiten/audio`.

## 15. Решения пользователя (2026-11-18)

- **Q1. Хитбокс игрока** — 12×12 (`Feel.Player.Hitbox = 12`), спрайт центрируется на центре бокса. Доводку у углов не делаем.
- **Q2. Звуковой банк** — поле `Sound *sound.Bank` в `game.Context`, создаётся один раз в `main()` через `sound.NewBank()`, в уровень передаётся через `State.Sound`. Глобального singleton нет.
- **Q3. Страховка пути NPC** — да: при `len(path) < 2` NPC стоит на месте (шаг 0). Остальной ИИ не трогаем — часть 3.
- **D1–D9** (раздел 3) одобрены.

Открытых вопросов нет. Любое структурное изменение сверх разделов 3 и 15 — только после согласования с пользователем.
