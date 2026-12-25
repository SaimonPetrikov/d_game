# ТЗ. Часть 2: визуал «Неоновая ночь» (палитра, свет, тревога, пост-эффекты, ноги)

Дата: 2026-11-23. Модуль `d_game`, Go 1.22, Ebiten v2.7.2.
Вторая из четырёх частей: 1) ощущение от игры — сделано (`docs/specs/2026-11-17-game-feel-shooting.md`), 2) визуал — это ТЗ, 3) ИИ врагов, 4) миссии.
ТЗ опирается на актуальный незакоммиченный код части 1 (сборка, `go vet` и тесты на момент написания зелёные).

## 1. Цель и контекст

Сейчас уровень залит ровным светом в серой палитре заготовки. Нужна атмосфера ночного налёта в духе неона 80-х: фиолетовая темнота, цветные лампы и неон, свет улицы из окон, режим тревоги с красными маячками и полицейскими стробами, VHS-пост-эффект, ограниченная палитра для всего арта и анимация ног у персонажей. Темнота здесь только атмосфера: на геймплей и ИИ она не влияет. Архитектуру не меняем: расширяем `State`, объекты сцены через `AddObject`/`AddGraphics`, прямые вызовы, все величины — в `config`.

## 2. Скоуп

**Входит:**
- палитра A (файл `.gpl` для Aseprite и Go-цвета), перевод процедурных цветов части 1 на палитру;
- пакет `lighting`: карта освещённости с мягкими источниками и клипом по комнате, режимы тревоги;
- пост-эффект (виньетка и VHS-полосы) через промежуточное изображение в `Game.Draw`;
- ноги игрока и охранников (слой под корпусом);
- расстановка света и комнат для `first_map`;
- отладочная клавиша тревоги;
- спецификация ассетов и заглушки ног.

**Вне рамок:**
- тени и окклюзия, темнота как геймплей (скрытность, восприятие ИИ);
- новые тайлы и банковская обстановка (часть 4);
- логика включения тревоги и полиции, сирена (часть 4);
- ИИ и стрельба врагов (часть 3);
- анимации смерти и варианты трупов;
- перенос света в Tiled (часть 4);
- HUD и шина событий;
- перекраска UI главного меню (ресурсы ebitenui в `ui_container/assets`);
- удаление неиспользуемых ассетов;
- отрисовка арта: делается после кода в основной сессии через `pixel-plugin` по разделу 10.

## 3. Решения

### 3.1. Согласованы пользователем

| # | Решение | Где |
|---|---|---|
| A1 | Новый пакет `lighting`. Карта освещённости заливается ambient. Источники рисуются аддитивно (`BlendLighter`) заранее сгенерированными мягкими спрайтами (круг, конус), окраска через `ColorScale`, клип по прямоугольнику комнаты через `SubImage`. Затем карта умножается на сцену и добавляется слабый проход «свечения» (Glow ≈ 0.16) | `lighting/` |
| A2 | `Game.Draw` рисует сцену в промежуточное изображение, затем Kage-пост-шейдер выводит его на экран (виньетка, VHS-полосы). Через это проходит и главное меню | `init.go`, `lighting/post.go` |
| A3 | Карта освещённости — объект сцены (`Graphics`). Добавляется в `LevelController.Init` после игрока. Всё, что создаётся позже (трассеры, частицы), рисуется поверх и «светится» само | `scenes/level_scene/level_controller.go` |
| A4 | Слой ног у `Player` и `Npc`: поворот по направлению движения, кадр — по пройденному пути, корпус — по прицелу или направлению взгляда. Только поля и код в `Draw`/`Update`. У трупа ног нет | `objects/player.go`, `objects/npc.go` |
| A5 | Источники и комнаты задаются в коде уровня, рядом с расстановкой NPC | `scenes/level_scene/` |
| A6 | Палитра A «Неоновая ночь», мягкий свет, виньетка и VHS. Тревога переключается отладочной клавишей по кругу | — |

### 3.2. Производные решения

Эти решения выведены в рамках существующих паттернов. D1–D11 одобрены пользователем 2026-12-25 вместе с ответами на Q1–Q6 (раздел 15).

- **D1. Размер карты освещённости — логический экран 340×240, а не карта 480×320.** Все источники, кроме ламп и окон, динамические (мерцание, маячки, фонарики, вспышки), так что перерисовка нужна каждый кадр и кешировать мировую карту бессмысленно. Экранная карта меньше по пикселям, не растёт с размером уровня (банки в части 4 крупнее) и накладывается одним `DrawImage` без смещения. Источники рисуются со смещением `Cam.X/Cam.Y`, как всё остальное, поэтому тряска совпадает.
- **D2. Красная пульсация тревоги идёт через ambient карты освещённости, а не через пост-шейдер.** Причины:
  - режим тревоги живёт в уровне, а `Game` о нём не знает; передача потребовала бы нового поля в `game.Context` (структурное изменение);
  - пульсация через ambient краснит только темноту, освещённые места остаются читаемыми — это и есть вид «аварийного света»;
  - меню не затрагивается автоматически.
- **D3. `lighting.Map` — `Graphics` без дженериков, как `particles.BloodLayer`.** Время она получает прямым вызовом `sceneState.Light.Update(delta)` из `LevelController.Update`. Так в `State` нет дженерика `lighting.Map[C]`. Во время hit-stop время света стоит вместе со сценой. Вспышка, созданная в кадре N, видна ровно `frames` кадров отрисовки, потому что контроллер обновляется раньше объектов.
- **D4. Новое поле `State.Light *lighting.Map`** (по образцу `Blood`). Охранник держит `light *lighting.Light` — указатель на свой фонарик и каждый кадр двигает его прямыми присваиваниями.
- **D5. Пост-шейдер и его uniform-ы лежат в пакете `lighting`** (`lighting/post.go`, Kage — в `lighting/shaders/post.go` с `//go:build ignore`, как `maps/shaders`). `init.go` вызывает `lighting.DrawPost`. Альтернатива — вопрос Q4.
- **D6. Конфиг разнесён по двум новым файлам:** `config/palette.go` (палитра) и `config/visual.go` (`var Visual`). `config/feel.go` только переводится на цвета палитры.
- **D7. Таблица света и комнат `first_map` — чистые функции в новом файле `scenes/level_scene/lights.go`.** `Init` только обходит их результат. Так таблицу можно проверить тестом без рендера.
- **D8. Общая логика ног — свободные функции в `objects/legs.go`** (по образцу `objects/weapon.go`: `canFire` и др.). Новых типов нет.
- **D9. Отладочная клавиша** — новое действие `controls.ActionDebugAlarm` на `input.KeyT`. Убирается или заменяется логикой в части 4.
- **D10. Летящие капли крови остаются неосвещёнными; решение без нового кода.** Капли берут цвета палитры `{BloodDark, BloodDark, Blood}`: в основном тёмные, поэтому в полумраке не «горят». Отпечатки идут тем же цветом в `BloodLayer`, который лежит под светом и затемняется как пол. Отдельный цвет пятна — вопрос Q2.
- **D11. Белая вспышка врага.** Охранник рисуется под картой освещённости, поэтому белый силуэт в темноте станет тёмно-фиолетовым. Решение без нового механизма: при попадании пуля создаёт короткую точечную вспышку света `Lights.Hit` в точке удара. Во время hit-stop вспышка тоже заморожена и видна весь стоп.

## 4. Требования и критерии приёмки

[Т] — unit-тест без рендера, [Р] — ручная проверка в игре. Время — в кадрах (60 = 1 с), углы — в радианах (0 = +X, по часовой при оси Y вниз), координаты — мировые px, если не сказано иное.

### R0. Сборка
- AC-0.1 [Р] `go build ./... && go vet ./... && go test ./...` зелёные после каждого шага раздела 12.

### R1. Палитра (`config/palette.go`, `assets/palette/neon_night.gpl`, `config/feel.go`)
- `config.Pal` — структура именованных цветов `color.RGBA` (непрозрачные, A = 255), 31 цвет (таблица ниже). Файл `assets/palette/neon_night.gpl` (GIMP Palette, открывается в Aseprite через Palette → Load) содержит те же цвета, в том же порядке, имя цвета = имя поля.
- `config.Premul(c, a)` — единственный способ получить полупрозрачный цвет палитры: `R,G,B = c·a/255` (целочисленно, вниз), `A = a`.
- Процедурные цвета части 1 переводятся на палитру (таблица ниже). В `particles/burst.go` запасной белый литерал заменяется на `config.Pal.White`. Матрица белого силуэта в `npc.go` уже даёт чистый белый = `Pal.White` и не меняется.
- Итоговый набор цветов может уточниться при рисовании арта. Тогда правятся оба файла, а тест AC-1.1 ловит рассинхрон.

| Поле `Pal` | Hex | Назначение |
|---|---|---|
| `Ambient` | `#1e1038` (30,16,56) | темнота, ambient света |
| `Outline` | `#140a24` | контуры спрайтов (добавлен) |
| `White` | `#ffffff` | белая вспышка врага, ядро искр (добавлен) |
| `FloorA` / `FloorB` | `#6a5a9a` / `#5f5090` | пол (Tile7) |
| `CarpetA` / `CarpetB` | `#8a3a8a` / `#9a4898` | ковёр (резерв части 4) |
| `VaultFloorA` / `VaultFloorB` | `#4a6080` / `#56708f` | пол хранилища (резерв) |
| `WallTop` / `WallEdge` | `#a08ad0` / `#5a4890` | верх и грань стены |
| `Glass` | `#2a3a80` | стекло окна (резерв) |
| `DeskA` / `DeskB` | `#8a4a70` / `#b06a98` | мебель (Tile13) |
| `Plant` | `#40c090` | растение (резерв) |
| `Door` | `#c0c8e0` | дверь (резерв) |
| `NeonPink` / `NeonCyan` | `#ff3fa4` / `#3ff0ff` | неон |
| `LampHall` / `LampOffice` / `LampCorridor` / `LampVault` | `#6fe0ff` / `#ff70d8` / `#b890ff` / `#80b0ff` | лампы |
| `Street` | `#ff9a40` | натриевый свет улицы |
| `Flashlight` | `#fff0d0` | фонарик, трассер, вспышка выстрела |
| `Player` | `#ff4fd8` | игрок |
| `Guard` | `#3f6dff` | охрана |
| `Skin` | `#f0c090` | кожа |
| `Blood` / `BloodDark` | `#c0102e` / `#600818` | кровь; тёмная — капли в полёте и тени (`BloodDark` добавлен) |
| `Alarm` | `#ff1a26` | тревога и красный полиции |
| `PoliceBlue` | `#2a5cff` | синий полиции |

| Ключ части 1 | Было | Стало |
|---|---|---|
| `Bullet.TracerColor` | {255,240,180,255} | `Pal.Flashlight` |
| `Bullet.GlowColor` | premult {90,70,30,90} | `Premul(Pal.Street, 90)` |
| `Blood.Colors` | 3 тёмно-красных | `{Pal.BloodDark, Pal.BloodDark, Pal.Blood}` (D10) |
| `Sparks.Colors` | белый, жёлтый, оранжевый | `{Pal.White, Pal.Flashlight, Pal.Street}` |
| `Dust.Colors` | серые premult | `{Premul(Pal.WallEdge,120), Premul(Pal.WallEdge,90), Premul(Pal.WallTop,110)}` |

- AC-1.1 [Т] Каждое поле `Pal` (обход через `reflect`) есть в `.gpl` строкой с тем же RGB и именем. Число цветов в файле равно числу полей.
- AC-1.2 [Т] Все цвета в `config.Feel` (`Bullet`, `Blood`, `Sparks`, `Dust`) и во всех `color.RGBA` из `config.Visual` равны цвету `Pal` или `Premul(цвет Pal, c.A)`.
- AC-1.3 [Т] `Premul({200,100,50,255}, 128) == {100,50,25,128}`, а `Premul(c, 255) == c`.
- AC-1.4 [Р] `grep -rn 'color.RGBA{' --include='*.go' . | grep -v _test.go | grep -v ui_container` находит литералы только в `config/palette.go`.
- AC-1.5 [Р] `.gpl` загружается в Aseprite, видно 31 цвет с именами.

### R2. Карта освещённости (`lighting/`, `scenes/level_scene/`)
- **Изображение.** `Map` лениво создаёт `img` размером `w×h` (логический экран) при первом `Draw`. `NewMap` изображений не создаёт — так `Map` можно тестировать.
- **Draw, по шагам:**
  1. `img.Fill(ambient)`. В `AlarmOff` ambient = `Visual.Light.Ambient`. Иначе — `ambientAt(Ambient, Alarm.PulseColor, alarmPulse(alarmFrame, PulsePeriod)·PulseDepth)`.
  2. Для каждого источника: комната = `l.Room`; если она пуста — `RoomAt(l.X, l.Y)`; если и та не найдена — без клипа.
  3. `clip, ok := screenClip(комната, Cam.X, Cam.Y, img.Bounds())`; при `!ok` источник пропускается (он вне экрана).
  4. `dst := img.SubImage(clip)`. В Ebiten 2.7.2 координаты отрисовки в под-изображение — это координаты исходного изображения (проверено по `adjustPosition`), поэтому `GeoM` не корректируется.
  5. Для каждого элемента `lightDraws(...)` рисуется спрайт:
     - `GeoM`: `Translate(−S/2, −S/2)`, `Scale(radius/(S/2))`, `Rotate(angle)`, `Translate(x+Cam.X, y+Cam.Y)`;
     - `ColorScale.ScaleWithColor(clr)`, затем `Scale(i, i, i, 1)`;
     - `Blend = ebiten.BlendLighter`, `Filter = FilterLinear`.
  6. Умножение на сцену: `screen.DrawImage(img, Blend{SrcRGB: DestinationColor, DstRGB: Zero, SrcAlpha: Zero, DstAlpha: One, Op: Add})`.
  7. Если `Glow > 0` — `screen.DrawImage(img, BlendLighter, ColorScale.Scale(g, g, g, 1))`.
- **Спрайты.** Генерируются один раз на процесс (кеш на уровне пакета, лениво — как шейдер стены, D6 части 1) из чистых функций:
  - круг: `radialPixels(S)`, пиксель = `falloff(r/(S/2))`;
  - конус: `conePixels(S, half, soft)`, вершина в центре текстуры, ось +X, пиксель = `falloff(r/(S/2)) · coneFalloff(θ, half, soft)`.
  Пиксели premultiplied белые: R = G = B = A = значение. `falloff(d) = (1−d²)²` при d < 1, иначе 0 — мягкий спад без ступенек. `coneFalloff`: 1 при |θ| ≤ half·(1−soft), smoothstep до 0 при |θ| = half, 0 дальше. Кеш конусов — по `half`.
- **Порядок слоёв:** тайлы → кровь → NPC → игрок → **свет** → объекты, созданные позже (трассеры, частицы).
- **Комнаты и источники `first_map`** — раздел 4.1. Порядок комнат задаёт приоритет `RoomAt`: сначала внутренние, потом коридоры.
- AC-2.1 [Т] `falloff`: 0 → 1, 1 → 0, при d > 1 — 0, монотонно убывает. `coneFalloff`: θ = 0 → 1; |θ| ≥ half → 0; |θ| ≤ half·(1−soft) → 1; симметрия по знаку θ.
- AC-2.2 [Т] `radialPixels(16)`: максимум в центре, углы 0, R = G = B = A. `conePixels`: пиксели с x < центра равны 0, на оси ненулевые.
- AC-2.3 [Т] `screenClip`: комната целиком на экране; частично (обрезана экраном); вне экрана → `false`; пустая комната → весь экран, `true`; смещение камеры (отрицательные `Cam.X/Y`) применено с `math.Floor`.
- AC-2.4 [Т] `RoomAt`: точка в пересечении двух комнат даёт первую по порядку; правая и нижняя границы не включаются (полуоткрытые); точка вне всех комнат — `false`.
- AC-2.5 [Т] Таблица уровня:
  - ни одна внешняя комната (hall, north, east, south) не пересекает интерьеры office (176,128)–(240,208) и vault (256,128)–(336,208);
  - каждый источник лежит внутри своей `Room`;
  - у всех, кроме маяков, `Feel != nil`.
- AC-2.6 [Р] Уровень тёмно-фиолетовый, комнаты освещены своими лампами с плавным спадом. Свет коридоров не попадает в офис и хранилище сквозь стены, и наоборот.
- AC-2.7 [Р] Трассеры и искры яркие поверх темноты. Пятна крови в тени тёмные, у ламп красные. Персонажи и трупы освещены по месту.
- AC-2.8 [Р] Изменение `Visual.Light.Ambient` и `Glow` заметно меняет картинку без правок кода.

### 4.1. Свет и комнаты `first_map` (`scenes/level_scene/lights.go`)

Карта 30×20 тайлов по 16 px (480×320). Игрок стартует в (20,20) — холл. Охранники — в (180,20), северный коридор. Центральный блок: стены, строки 7–13, столбцы 10–21. Он разделён перегородкой (столбец 15, проём в строке 10) на офис (запад, дверь в столбце 10, строка 11) и хранилище (восток). Вокруг блока — кольцо: холл, северный, восточный и южный коридоры. Прямоугольники включают свои стены, поэтому общая стена освещается с обеих сторон, но свет не проходит на пол соседней комнаты. Ниже прямоугольники заданы как `image.Rect(x0,y0,x1,y1)`, полуоткрытые.

| # (приоритет) | Комната | Rect (px) |
|---|---|---|
| 1 | office | (160,112)–(256,224) |
| 2 | vault | (240,112)–(352,224) |
| 3 | hall | (0,0)–(176,320) |
| 4 | north | (160,0)–(480,128) |
| 5 | east | (336,96)–(480,240) |
| 6 | south | (0,208)–(480,320) |

| Источник | Kind | X,Y | Angle | Phase | Room | Feel |
|---|---|---|---|---|---|---|
| L1, L2 | Lamp | (80,64), (80,216) | — | — | hall | `Lights.LampHall` |
| L3 | Neon | (20,140) | — | 0 | hall | `Lights.NeonPink` |
| L4, L5 | Lamp | (216,72), (424,56) | — | — | north | `Lights.LampCorridor` |
| L6 | Neon | (312,20) | — | 17 | north | `Lights.NeonCyan` |
| L7 | Lamp | (408,168) | — | — | east | `Lights.LampCorridor` |
| L8, L9 | Lamp | (264,264), (424,264) | — | — | south | `Lights.LampCorridor` |
| L10 | Lamp | (208,168) | — | — | office | `Lights.LampOffice` |
| L11 | Lamp | (296,168) | — | — | vault | `Lights.LampVault` |
| W1, W2, W3 | Window | (88,312), (248,312), (408,312) | −π/2 | 0, 9, 18 | south | `Lights.Window` |
| W4 | Window | (472,56) | π | 27 | north | `Lights.Window` |
| W5 | Window | (472,184) | π | 5 | east | `Lights.Window` |
| B1–B4 | Beacon | (88,152), (344,64), (168,280), (312,184) | 0, 1.2, 2.4, 3.6 (фаза) | — | hall, north, south, vault | — (`Alarm.Beacon*`) |

Все лампы, неоны и маяки стоят на клетках пола, окна — на клетках внешних стен (проверено по `first_map.json`). Отдельного тайла окна нет (новые тайлы — часть 4): окно — только источник света.

### R3. Типы источников (`lighting/light.go`)
`lightDraws(l, alarm, frame, alarmFrame)` возвращает список отрисовок спрайтов. Выключенный источник (`Off`), `Feel == nil` (кроме маяка), `Radius ≤ 0` или `Intensity ≤ 0` дают пустой список.

| Kind | Отрисовки |
|---|---|
| `KindLamp` | круг (`Feel`) |
| `KindNeon` | круг; интенсивность × `neonFlicker(frame, Phase, Lights.Neon)` |
| `KindWindow` | конус (`Angle`, `Feel.HalfAngle`). В `AlarmPolice` дополнительно конус `Alarm.StrobeRed` и/или `StrobeBlue` с интенсивностью × значения `policeStrobe(alarmFrame, Phase, StrobePeriod, StrobeFlashFrames)` |
| `KindBeacon` | в `AlarmOff` ничего. Иначе θ = `beaconAngle(alarmFrame, Angle, BeaconSpeed)`: два конуса `BeaconCone` под θ и θ+π, плюс круг `BeaconCore` |
| `KindFlashlight` | конус (`Angle`, `Feel.HalfAngle`); позицию, угол и `Off` задаёт владелец |
| `KindFlash` | круг, пока `ttl > 0`; создаётся только через `Map.Flash` |

- `neonFlicker`: гул `1 − HumDepth·(0.5+0.5·sin(2π(frame+phase)/HumPeriod))`. Провал: детерминированный целочисленный хеш от `(frame+phase)/DropFrames`; если `хеш % 1000 < DropPerMille` — результат × `DropLevel`. Без `math/rand`.
- `policeStrobe`: `p = (frame+phase) mod period` (неотрицательный). Первая половина периода — красный, вторая — синий. Внутри половины `q` вспышка горит при `q < F` или `2F ≤ q < 3F` (двойная вспышка). Возвращает (1,0), (0,1) или (0,0). При `period ≤ 0` — (0,0).
- `beaconAngle = phase + speed·alarmFrame·config.UpdateWithDelta`.
- **Динамические источники:**
  - **Фонарик охранника.** Создаётся в `newNpc` через `state.Light.Add(...)`, если `state.Light != nil`; начальная позиция — центр NPC. Живой NPC в конце `Update` (в обеих ветках: движется или стоит) ставит `X, Y` = центр, `Angle` = `facing`. `TakeHit` на убийстве ставит `Off = true`. При `light == nil` — no-op.
  - **Вспышка выстрела.** `Player.fire` вызывает `state.Light.Flash(center + dir·Lights.MuzzleOffset, &Lights.Muzzle, f.MuzzleFlashFrames)`. Смещение малое (4 px), чтобы точка оставалась в комнате игрока.
  - **Попадание в NPC.** `Flash(hit.Point, &Lights.Hit, Feel.Impact.NpcFlashFrames)` (D11).
  - **Попадание в стену.** `Flash(hit.Point + hit.Normal·Lights.SparkBackoff, &Lights.Spark, Lights.SparkFrames)`. Сдвиг по нормали выводит точку из клетки стены на сторону стрелка, иначе `RoomAt` мог бы выбрать комнату за стеной.
- AC-3.1 [Т] Таблица `lightDraws`: каждый Kind × каждый `Alarm` — число отрисовок, конус или круг, углы. В том числе: маяк в `AlarmOff` → 0, в `AlarmOn` → 3 с углами θ и θ+π; окно в `AlarmPolice` на «красной» фазе → 2; `Off` → 0; `Feel == nil` → 0 без паники.
- AC-3.2 [Т] `neonFlicker` всегда в `[DropLevel·(1−HumDepth), 1]`; одинаковые аргументы дают одинаковый результат; при `DropPerMille = 0` результат ≥ `1−HumDepth`; при `1000` ≤ `DropLevel`.
- AC-3.3 [Т] `Flash(…, 2)`, затем два `Update` — вспышка видна после первого `Update` и удалена после второго. `Flash` на `nil *Map`, при `frames ≤ 0` или `f == nil` — no-op.
- AC-3.4 [Т] Смертельный `TakeHit` на NPC с фонариком ставит `light.Off = true`. Существующий `TestNpcCorpseUpdate` (фонарика нет) проходит.
- AC-3.5 [Р] Проверить в игре:
  - неон изредка подмигивает, и не синхронно;
  - конус фонаря охранника смотрит по ходу движения и гаснет при смерти;
  - каждый выстрел подсвечивает игрока и окружение, очередь автомата «стробит»;
  - убийство в тёмном углу даёт видимую белую вспышку;
  - попадание в стену даёт короткий оранжевый отсвет со стороны стрелка, не за стеной.

### R4. Тревога (`lighting/map.go`, `scenes/level_scene/level_controller.go`, `controls/*`)
- Режимы `AlarmOff → AlarmOn → AlarmPolice → AlarmOff` (`Alarm.Next()`).
- `SetAlarm(a)`: при переходе из `AlarmOff` обнуляет `alarmFrame`, чтобы пульсация и маяки стартовали с фазы. `Update` увеличивает `frame` всегда, а `alarmFrame` — только при `alarm != AlarmOff`.
- `alarmPulse(f, period) = 0.5 − 0.5·cos(2π·f/period)`, при `period ≤ 0` — 1. `ambientAt(base, peak, k)` — покомпонентный lerp, `k` зажат в [0,1], A = 255.
- `LevelController.Update`:
  - после `ChangeScene` (рестарт) — сразу `return`, иначе дальнейшие строки тронут свет новой сцены;
  - `ActionIsJustPressed(ActionDebugAlarm)` → `SetAlarm(Alarm().Next())`;
  - `sceneState.Light.Update(delta)`.
- AC-4.1 [Т] `Next()` по кругу. Переход Off → On обнуляет `alarmFrame`. `Update` увеличивает счётчики по правилу выше.
- AC-4.2 [Т] `alarmPulse(0,60) = 0`, `(30,60) = 1`, `(60,60) = 0`. `ambientAt` при k = 0 даёт base, при k = 1 — peak, при k = 2 — peak.
- AC-4.3 [Т] `beaconAngle(60, 0.5, π) = 0.5+π`. `policeStrobe` при period 36 и F = 4:
  - p = 0, 9 → красный;
  - p = 5, 13 → выкл.;
  - p = 18, 27 → синий;
  - p = 35 → выкл.;
  - фаза сдвигает шаблон;
  - отрицательный `frame+phase` не паникует.
- AC-4.4 [Р] T переключает режимы по кругу:
  - тишина;
  - тревога: четыре красных маяка с двумя вращающимися конусами, темнота пульсирует красным примерно раз в секунду;
  - тревога + полиция: из окон красно-синие стробы, окна мигают не синхронно;
  - снова тишина.
  R возвращает тишину.
- AC-4.5 [Р] Во время hit-stop маяки, стробы и мерцание замирают вместе с миром.

### R5. Пост-эффект (`init.go`, `lighting/post.go`, `lighting/shaders/post.go`)
- **`Game`.** Новые поля `frame int` и `offscreen *ebiten.Image`. `frame++` — в каждом `Game.Update` до проверки hit-stop: полосы бегут и во время стопа, это эффект экрана, а не мира.
- **`Game.Draw`:**
  1. Лениво `offscreen = NewImage(ScreenWidth, ScreenHeight)`, затем `Clear()`.
  2. `CurrentScene().Draw(offscreen)`.
  3. `lighting.DrawPost(screen, offscreen, g.frame)`.
  4. `DebugPrintAt` — как сейчас.
- **`DrawPost`.** Шейдер компилируется лениво один раз (кеш пакета). При ошибке — один `log.Printf` и далее простой `screen.DrawImage(src)`; так же при `Post.Enabled = false`. Иначе `DrawRectShader(w, h, shader, Images[0]=src, Uniforms=postUniforms(...))`.
- **Kage** (`//kage:unit pixels`). `p` — позиция в пикселях назначения минус `imageDstOrigin()`.
  1. Полоса: `t = 1 − |p.y − BandY|/(BandHeight/2)`. При `t > 0` выборка сдвигается по X на `BandShift·t·sign(sin(Time·0.7 + p.y))` px, и к RGB добавляется `BandStrength·t`.
  2. Строки развёртки: если `mod(floor(p.y), ScanlinePeriod) == ScanlinePeriod−1`, RGB × `(1−ScanlineStrength)`.
  3. Виньетка: `d = length((p/Size − 0.5)·vec2(Size.x/Size.y, 1))`, RGB × `1 − VignetteStrength·smoothstep(VignetteRadius, VignetteRadius+VignetteSoftness, d)`.
  Альфа не меняется. Выборка — `imageSrc0At` (вне границ — прозрачный).
- **`postUniforms(f, frame, w, h)`** — чистая функция, считает в Go:
  - `Time = frame`, `Size = [w, h]`;
  - `BandY = mod(frame·BandSpeed, h+BandHeight) − BandHeight/2`;
  - `ScanlineStrength = 0` при `ScanlinePeriod ≤ 1`;
  - остальные — копии полей `PostFeel`.
- **Меню** тоже проходит через пост-эффект. Координаты мыши не меняются: `offscreen` совпадает с логическим экраном 1:1.
- AC-5.1 [Т] `postUniforms` содержит все ключи шейдера. `BandY` при frame = 0 и при frame, где полоса проходит экран и возвращается (по модулю). `ScanlinePeriod = 1` → `ScanlineStrength = 0`.
- AC-5.2 [Р] Углы затемнены, видны строки и медленно ползущая полоса с лёгким сдвигом. В меню текст кнопки читается, клик попадает в кнопку.
- AC-5.3 [Р] При `Post.Enabled = false` картинка как до части 2. Если временно сломать шейдер — в логе одна строка, игра работает без эффекта.

### R6. Ноги (`objects/legs.go`, `objects/player.go`, `objects/npc.go`)
- **Загрузка.** Кадры грузятся один раз в конструкторе: `loadStrip(path, FrameSize)` режет горизонтальную ленту через `SubImage`. Число кадров `n = stripFrames(width, FrameSize) = width / FrameSize`. Кадр 0 — покой, кадры 1…n−1 — шаг. При `n == 0` — один `log.Printf`, ноги не рисуются.
- **`Update`.** До движения `before := Center()`. После `MoveAndSlide`:
  - `step := Center() − before`;
  - `legsAngle, stride, moving := legsStep(legsAngle, stride, step, delta, feel)`;
  - `legsFrame = walkFrame(stride, feel, n−1, moving)`.
  Шаг считается по фактическому смещению, поэтому упор в стену даёт покой, а скольжение — шаг.
- **`legsStep`.** `moving = |step| > 0 && delta > 0 && |step|/delta ≥ MinSpeed` (нулевой шаг — всегда покой, даже при `MinSpeed = 0`). Если движется: `stride += |step|`, `angle = turnTowards(angle, atan2(step), TurnRate·delta)`. Иначе `stride = 0`, угол сохраняется.
- **`walkFrame`.** Если не движется или `walkFrames ≤ 0` — 0. Если `FrameDistance ≤ 0` — 1. Иначе `1 + int(stride/FrameDistance) % walkFrames`.
- **`turnTowards`.** Поворот по кратчайшей дуге через ±π, без перелёта. При `maxStep ≤ 0` — сразу цель.
- **`Draw`.** Сначала ноги (кадр `legsFrame`, пивот (8,8), угол `legsAngle`, в центре бокса, без отдачи), потом корпус, как сейчас.
  - У игрока корпус повёрнут по прицелу.
  - У NPC корпус повёрнут по `facing`. Ноги рисуются только если `!dead`. При `flashFrames > 0` ноги живого NPC тоже белым силуэтом.
- Параметры: `Visual.PlayerLegs` и `Visual.NpcLegs`.
- AC-6.1 [Т] `walkFrame`:
  - stride 0 и движение → 1;
  - `FrameDistance·W − ε` → W;
  - `FrameDistance·W` → 1;
  - покой → 0;
  - W = 0 → 0.
  `stripFrames(112,16) = 7`, `(15,16) = 0`.
- AC-6.2 [Т] `turnTowards`: от 3.0 к −3.0 угол растёт (через π); шаг не перелетает цель; `maxStep = 0` → цель. `legsStep`: порог `MinSpeed`, сброс `stride` в покое, угол по шагу.
- AC-6.3 [Р] Игрок:
  - ноги идут по направлению движения, корпус смотрит на курсор (при движении спиной вперёд ноги и корпус расходятся);
  - стоя — кадр покоя;
  - темп шагов растёт со скоростью.
- AC-6.4 [Р] Охранники шагают по пути, у трупа ног нет.
- AC-6.5 [Р] Замена `legs.png` лентой с другим числом кадров (5 или 7) работает без правок кода.

### R7. Ассеты
- Весь арт подменяется файлами по разделу 10, без правок кода. До арта игра работает на текущих спрайтах и заглушках ног (шаг 8).
- AC-7.1 [Р] После замены арта:
  - игра запускается;
  - вспышка выстрела и трассер начинаются у конца ствола;
  - ноги центрированы под корпусом;
  - труп лежит головой по направлению пули (иначе подбирается `Feel.Npc.CorpseAngleOffset`, без правок кода).

### R8. Конфиг
- Все параметры раздела 9 читаются из `config.Visual` в момент использования. Литералов визуальных величин в коде нет, кроме размеров и пивотов спрайтов.
- AC-8.1 [Р] Изменение, например, `Visual.Alarm.BeaconSpeed` или `Visual.PlayerLegs.FrameDistance` и пересборка меняют поведение без правок других файлов.

## 5. Контракты

```go
// config/palette.go
type Palette struct {
	Ambient, Outline, White, FloorA, FloorB, CarpetA, CarpetB, VaultFloorA, VaultFloorB,
	WallTop, WallEdge, Glass, DeskA, DeskB, Plant, Door, NeonPink, NeonCyan,
	LampHall, LampOffice, LampCorridor, LampVault, Street, Flashlight,
	Player, Guard, Skin, Blood, BloodDark, Alarm, PoliceBlue color.RGBA
}
var Pal = Palette{ /* раздел R1 */ }
func Premul(c color.RGBA, a uint8) color.RGBA

// config/visual.go — типы раздела 9; var Visual = VisualConfig{...}

// controls/actions.go: + ActionDebugAlarm (после ActionRestart); default_keymap.go: {input.KeyT}

// lighting/light.go
type Kind int
const (KindLamp Kind = iota; KindNeon; KindWindow; KindBeacon; KindFlashlight; KindFlash)
type Alarm int
const (AlarmOff Alarm = iota; AlarmOn; AlarmPolice; alarmCount)
func (a Alarm) Next() Alarm
type Light struct {
	Kind  Kind
	X, Y  float64           // мировые px
	Angle float64           // конус: направление; маяк: начальная фаза
	Phase int               // сдвиг в кадрах: мерцание, строб
	Room  image.Rectangle   // клип в мировых px; пустой — RoomAt(X, Y) при Draw
	Feel  *config.LightFeel // не используется у KindBeacon
	Off   bool
	ttl   int // KindFlash
}
// неэкспортируемые чистые функции:
func falloff(d float64) float64
func coneFalloff(theta, half, softness float64) float64
func neonFlicker(frame, phase int, f config.FlickerFeel) float64
func policeStrobe(frame, phase, period, flash int) (red, blue float64)
func beaconAngle(alarmFrame int, phase, speed float64) float64
func alarmPulse(alarmFrame, period int) float64
func ambientAt(base, peak color.RGBA, k float64) color.RGBA
type lightDraw struct {
	cone                         bool
	half, x, y, angle, radius    float64
	clr                          color.RGBA
	intensity                    float64
}
func lightDraws(l *Light, a Alarm, frame, alarmFrame int, dst []lightDraw) []lightDraw
func screenClip(room image.Rectangle, camX, camY float64, screen image.Rectangle) (image.Rectangle, bool)

// lighting/map.go
type Map struct { /* cam, w, h, rooms, lights []*Light, flashes []Light, alarm, frame, alarmFrame, img, draws */ }
func NewMap(cam *camera.Camera, w, h int) *Map               // без ebiten.NewImage
func (m *Map) AddRoom(r image.Rectangle)                     // порядок = приоритет RoomAt
func (m *Map) RoomAt(x, y float64) (image.Rectangle, bool)
func (m *Map) Add(l Light) *Light                            // постоянный источник
func (m *Map) Flash(x, y float64, f *config.LightFeel, frames int) // nil-safe по m
func (m *Map) SetAlarm(a Alarm)
func (m *Map) Alarm() Alarm
func (m *Map) Update(delta float64)                          // вызывает LevelController.Update
func (m *Map) Draw(screen *ebiten.Image)
func (m *Map) IsDisposed() bool                              // false

// lighting/sprite.go
func radialPixels(size int) []byte
func conePixels(size int, half, softness float64) []byte
func radialSprite() *ebiten.Image          // кеш на процесс
func coneSprite(half float64) *ebiten.Image // кеш по half

// lighting/post.go (+ //go:embed shaders/post.go)
func DrawPost(dst, src *ebiten.Image, frame int)
func postUniforms(f config.PostFeel, frame, w, h int) map[string]any

// objects/scene.go: State + Light *lighting.Map

// objects/legs.go
func stripFrames(width, frameSize int) int
func loadStrip(path string, frameSize int) []*ebiten.Image
func walkFrame(stride float64, f config.LegsFeel, walkFrames int, moving bool) int
func turnTowards(cur, target, maxStep float64) float64
func legsStep(angle, stride float64, step Vector, delta float64, f config.LegsFeel) (newAngle, newStride float64, moving bool)
func drawLegs(screen *ebiten.Image, frames []*ebiten.Image, frame int, angle float64, center Vector, camX, camY float64, white bool)

// objects/player.go — новые поля: legs []*ebiten.Image; legsAngle, stride float64; legsFrame int
// objects/npc.go    — те же поля + light *lighting.Light

// scenes/level_scene/lights.go
func firstMapRooms() []image.Rectangle
func firstMapLights() []lighting.Light

// init.go — Game: + frame int; offscreen *ebiten.Image
```

`LevelController.Init` — новый порядок:
1. Сброс: `sceneState`, `Space`, `HitStopFrames`.
2. `PathMap`, `Cam`.
3. Карта, затем `BloodLayer`.
4. `sceneState.Light = lighting.NewMap(Cam, ScreenWidth, ScreenHeight)`, затем `AddRoom` и `Add` по таблицам 4.1.
5. NPC (фонарики создаются в `newNpc`).
6. Игрок.
7. **`s.AddGraphics(sceneState.Light)`**.
8. Камера.

## 6. Поток кадра

**Update** (тик 60 Гц):
1. `Game.Update` → `input.Update` → `g.frame++`.
2. `ConsumeHitStopFrame()`: при `true` — выход; мир, свет и ноги стоят.
3. `RootScene.UpdateWithDelta` → `LevelController.Update`: R → `ChangeScene` и `return`; T → `SetAlarm(Next)`; `Light.Update`: `frame++`, `alarmFrame++`, `ttl--` у вспышек, удаление погасших.
4. `mapNode`, тайлы.
5. NPC: путь, `MoveAndSlide`, ноги, фонарик (`X`, `Y`, `Angle`).
6. `Player`: прицел, оружие, движение, ноги, таймеры, выстрел (`Light.Flash` у дула), камера.
7. Пули: попадание → `Flash` hit или spark.
8. Всплески частиц.

**Draw:**
1. `offscreen.Clear()`.
2. Слои по порядку `AddGraphics`:
   1. Тайлы (стены с шейдером повреждений).
   2. `BloodLayer`.
   3. NPC: ноги → корпус или труп, белый силуэт при `flashFrames`.
   4. Игрок: ноги → корпус с отдачей.
   5. **`lighting.Map`**: ambient → источники в клипах → умножение → свечение.
   6. Объекты, созданные после `Init`, в порядке создания: трассеры, искры, пыль, капли (неосвещённые).
3. `lighting.DrawPost(screen, offscreen, frame)`.
4. `DebugPrintAt` (без изменений).

**Главное меню:** UI ebitenui рисуется в `offscreen`, затем `DrawPost`. Света нет — сцена меню без `lighting.Map`.

## 7. Ошибки и граничные случаи

- Нет `legs.png` → `utils.LoadImage` делает `log.Fatal`, как и для всех спрайтов. Поэтому заглушки кладутся до подключения кода ног (шаг 8). Лента уже кадра → ноги не рисуются, один лог.
- Шейдер пост-эффекта не скомпилировался → один лог, простой вывод без эффекта.
- `State.Light == nil` (тесты): `Flash` — no-op на nil-ресивере. У NPC без фонарика `light == nil` проверяется перед записью.
- Источник с пустой `Room`, точка вне всех комнат → рисуется без клипа. Для актёров на карте такого не бывает: все клетки пола покрыты комнатами (проверено по карте).
- Источник вне экрана → `screenClip` пустой → пропуск, `SubImage` не создаётся.
- Камера заходит за край карты до 50 px (`Constrain`): там сцена прозрачна, после умножения остаётся чёрной, свечение даёт едва заметный фиолетовый — допустимо.
- Динамический свет на границе комнат (дверной проём) переключает клип скачком, когда центр NPC или игрока переходит в другую комнату — допустимо (раздел 14).
- Точка попадания в стену лежит на грани стены, а клетки стен входят в обе соседние комнаты. Поэтому вспышка сдвигается по нормали на `SparkBackoff` к стрелку.
- Рестарт: создаётся новая `Map` в режиме `AlarmOff`. Спрайты-градиенты и шейдер — в кеше пакета и не пересоздаются. Изображение карты света создаётся заново, старое собирает GC.
- Hit-stop: `Update` не вызывается, свет и ноги стоят, вспышка попадания держится весь стоп (D11). Нажатие T во время стопа теряется, как и R в части 1.
- Охранник умер в кадре с фонариком: `Off` ставится в `TakeHit`, в тот же кадр конус уже не рисуется.

## 8. Конкурентность и БД

Вся логика однопоточная, в `Update` и `Draw` игрового цикла. Кеши спрайтов и шейдера инициализируются лениво из `Draw` без мьютексов (как кеш стен в части 1). Горутин, `context` и таймаутов нет. БД в проекте нет — не затрагивается.

## 9. Конфигурация (`config/visual.go`, `var Visual`)

Переменных окружения нет. Значения ниже — стартовые, для подбора на глаз.

| Ключ | Дефолт | Смысл |
|---|---|---|
| `Light.Ambient` | `Pal.Ambient` | цвет темноты |
| `Light.Glow` | 0.16 | доля аддитивного свечения |
| `Light.TextureSize` | 128 | сторона текстуры спрайта света (px) |
| `Light.ConeSoftness` | 0.35 | доля полуугла под мягкий край конуса |
| `Lights.LampHall` | `Pal.LampHall`, R 96, I 0.9 | `LightFeel{Color, Radius, Intensity, HalfAngle}` |
| `Lights.LampOffice` | `Pal.LampOffice`, R 64, I 0.9 | |
| `Lights.LampCorridor` | `Pal.LampCorridor`, R 72, I 0.8 | |
| `Lights.LampVault` | `Pal.LampVault`, R 72, I 0.9 | |
| `Lights.NeonPink` / `NeonCyan` | `Pal.NeonPink` R 56 I 0.8 / `Pal.NeonCyan` R 48 I 0.8 | |
| `Lights.Neon` | HumDepth 0.08, HumPeriod 47, DropPerMille 40, DropFrames 3, DropLevel 0.25 | мерцание |
| `Lights.Window` | `Pal.Street`, R 88, I 0.6, Half 0.45 | конус окна |
| `Lights.Flashlight` | `Pal.Flashlight`, R 80, I 0.85, Half 0.32 | фонарик охранника |
| `Lights.Muzzle` / `MuzzleOffset` | `Pal.Flashlight`, R 56, I 1.0 / 4 px | длительность = `WeaponFeel.MuzzleFlashFrames` |
| `Lights.Hit` | `Pal.White`, R 24, I 1.0 | длительность = `Impact.NpcFlashFrames` |
| `Lights.Spark` / `SparkFrames` / `SparkBackoff` | `Pal.Street`, R 20, I 0.7 / 2 / 2 px | I = 0 выключает |
| `Alarm.PulsePeriod` / `PulseDepth` / `PulseColor` | 60 / 0.3 / `Pal.Alarm` | пульсация ambient |
| `Alarm.BeaconCone` | `Pal.Alarm`, R 96, I 0.9, Half 0.28 | |
| `Alarm.BeaconCore` | `Pal.Alarm`, R 14, I 0.9 | |
| `Alarm.BeaconSpeed` | 4.2 рад/с | |
| `Alarm.StrobeRed` / `StrobeBlue` | `Pal.Alarm` / `Pal.PoliceBlue`, R 96, I 0.9 / 1.0, Half 0.5 | |
| `Alarm.StrobePeriod` / `StrobeFlashFrames` | 36 / 4 | кадры |
| `Post.Enabled` | true | |
| `Post.VignetteStrength / Radius / Softness` | 0.45 / 0.45 / 0.5 | |
| `Post.ScanlineStrength / ScanlinePeriod` | 0.10 / 2 | |
| `Post.BandSpeed / BandHeight / BandStrength / BandShift` | 0.6 px/кадр / 12 px / 0.05 / 1 px | |
| `PlayerLegs` | FrameSize 16, FrameDistance 5, MinSpeed 6, TurnRate 18 | `LegsFeel`: px, px, px/с, рад/с (0 — мгновенно) |
| `NpcLegs` | FrameSize 16, FrameDistance 3, MinSpeed 4, TurnRate 12 | |

Типы:
- `VisualConfig{Light LightingFeel; Lights LightsFeel; Alarm AlarmFeel; Post PostFeel; PlayerLegs, NpcLegs LegsFeel}`;
- `LightFeel{Color color.RGBA; Radius, Intensity, HalfAngle float64}`;
- `FlickerFeel{HumDepth float64; HumPeriod, DropPerMille, DropFrames int; DropLevel float64}`.

## 10. Спецификация ассетов

**Общее:**
- PNG RGBA, только цвета `assets/palette/neon_night.gpl`;
- без антиалиаса вне палитры, без trim и padding;
- угол 0 — спрайт смотрит вправо (+X);
- исходники `.aseprite` лежат рядом с PNG (как существующий `assets/policeman/policeman.aseprite`);
- ленты экспортируются через Export Sprite Sheet → Horizontal Strip, без отступов.

Код уже использует перечисленные ниже файлы. Перерисовываются только они.

| Файл | Размер | Кадры | Пивот | Ориентация и требования | Исходник |
|---|---|---|---|---|---|
| `assets/player/Handgun1.png`, `Handgun2.png` | 30×16 | 1 | (8,8) — центр головы и плеч = центр хитбокса | корпус, руки, пистолет вдоль +X; конец ствола в (28,8) (`MuzzleOffset` 20); в `*2` вспышка в x 26–29 | `assets/player/player.aseprite` (30×16, 4 кадра с тегами, экспорт каждого кадра в свой PNG) |
| `assets/player/MachineGun1.png`, `MachineGun2.png` | 30×16 | 1 | (8,8) | то же с автоматом | там же |
| `assets/player/legs.png` (**новый**) | (1+W)·16 × 16, W = 4–6 | лента: 0 — покой, 1…W — цикл шага | (8,8) кадра | шаг вдоль +X; ступни в радиусе ≤ 7 px от пивота; в покое ступни рядом, симметрично оси y = 8; цвет — тёмные оттенки (`Outline`, тени `Player`). **Сделано (2026-12-25):** W = 6, ступни 5×3 со скруглёнными концами, ряды 5–7 и 9–11; в покое центр ступней x = 7 (под центром корпуса 7,5, а не пивота); смещение левой ступни по X по кадрам 1…6 — 3, 5, 3, −3, −5, −3, у правой — с обратным знаком. В крайних кадрах пятка заходит на 8 px от пивота (не 7): иначе корпус почти целиком закрывает ноги | `assets/player/legs.aseprite` |
| `assets/policeman/policeman.png` | 16×16 | 1 | (8,8) | охранник сверху, без ног, смотрит +X; форма `Guard`, фонарик в руке вперёд | `assets/policeman/policeman.aseprite` (есть) |
| `assets/policeman/policeman_dead.png` | 20×20 | 1 | (10,10) | труп сверху, лежит вдоль оси X, голова в +X (при `CorpseAngleOffset = 0` голова — по направлению пули); сейчас там боковой вид — заменить | `assets/policeman/policeman_dead.aseprite` |
| `assets/policeman/legs.png` (**новый**) | как у игрока | как у игрока | (8,8) | как у игрока, цвет — тени `Guard` | `assets/policeman/legs.aseprite` |
| `assets/map/Tile{2,3,4,5,6,7,8,10,11,12,13,15}.png` | 16×16 | 1 | левый верхний угол, без поворота | сохранить расположение контуров по краям каждого ID: карта собрана из них как из автотайлов. 7 — пол (`FloorA/B`, бесшовный при укладке 2×2); стены — верх `WallTop`, грань и контур `WallEdge`/`Outline`; 13 — одиночный блок-препятствие (мебель, `DeskA/B`) | `assets/map/tileset.aseprite` (64×64, сетка 16×16, ячейка k = Tile{k+1}; экспорт только используемых) |

**Не перерисовываются:**
- `assets/masks/wall/1–3.png` — шейдер повреждений использует только альфа-канал, цвет не виден; `4.png` не используется (`wallMaskCount = 3`);
- `assets/items/*` (10 файлов), `assets/animations/bullet/*`, `assets/BulletProjectile.png`, `Tile1/9/14/16.png` — кодом не используются;
- `ui_container/assets/*` — UI меню, вне рамок.

**Заглушки (шаг 8, до арта):**
- `legs.png` для игрока и охранника — лента 7 кадров 16×16: две ступни-прямоугольника 4×3 px цвета `Outline` с центрами при y = 5 и y = 11;
- в кадре 0 обе ступни при x = 8; в кадре k (1…6) смещение левой ступни по X = `round(3·sin(2π(k−1)/6))`, у правой — с обратным знаком;
- генерируются одноразовым скриптом вне репозитория (или рисуются в Aseprite). Кода процедурных ног в игре нет;
- остальные спрайты до арта остаются текущими.

## 11. Затрагиваемые файлы

| Файл | Статус | Что меняется |
|---|---|---|
| `init.go` | изменение | `Game.frame`, `offscreen`; `frame++` в `Update`; `Draw` через `offscreen` и `lighting.DrawPost` |
| `config/palette.go`, `config/palette_test.go` | **новые** | `Palette`, `Pal`, `Premul`; тесты AC-1.1…1.3 |
| `config/visual.go` | **новый** | типы и `var Visual` |
| `config/feel.go` | изменение | цвета на `Pal`/`Premul` |
| `assets/palette/neon_night.gpl` | **новый** | палитра для Aseprite |
| `controls/actions.go`, `controls/default_keymap.go` | изменение | `ActionDebugAlarm` → `KeyT` |
| `lighting/light.go`, `map.go`, `sprite.go`, `post.go`, `shaders/post.go`, `*_test.go` | **новый пакет** (согласован, A1) | раздел 5 |
| `objects/scene.go` | изменение | поле `Light *lighting.Map` |
| `objects/legs.go`, `objects/legs_test.go` | **новые** | функции ног |
| `objects/player.go` | изменение | ноги; `Light.Flash` в `fire` |
| `objects/npc.go`, `objects/npc_test.go` | изменение | ноги; фонарик в `newNpc`/`Update`/`TakeHit`; тест AC-3.4 |
| `objects/bullet.go` | изменение | `Flash` hit/spark в `hitNpc`/`hitWall` |
| `particles/burst.go` | изменение | запасной белый → `config.Pal.White` |
| `scenes/level_scene/level_controller.go` | изменение | создание `Map`, комнаты и источники, `AddGraphics` после игрока; в `Update` — `return` после рестарта, клавиша T, `Light.Update` |
| `scenes/level_scene/lights.go`, `lights_test.go` | **новые** | `firstMapRooms`, `firstMapLights`; AC-2.5 |
| `assets/player/legs.png`, `assets/policeman/legs.png` | **новые** | заглушки, затем арт |
| PNG и `.aseprite` из раздела 10 | изменение/новые | арт после кода (основная сессия, pixel-plugin) |

Внешних зависимостей не добавляется. `go.mod` не меняется.

## 12. Порядок реализации

Каждый шаг завершается `go build ./... && go vet ./... && go test ./...` и указанной ручной проверкой.

0. **База.** Убедиться, что всё зелёное (на 2026-11-23 — да).
1. **Палитра.** `config/palette.go`, `.gpl`, тесты AC-1.1…1.3; цвета `feel.go` и запасной белый в `burst.go`. Проверка: AC-1.4, AC-1.5; в игре трассер, искры и кровь в новых цветах.
2. **Конфиг и клавиша.** `config/visual.go` со всеми типами и дефолтами, `ActionDebugAlarm`. Проверка: поведение не изменилось.
3. **Пост-эффект.** `lighting/shaders/post.go`, `lighting/post.go`, тест AC-5.1, `Game.Draw` через `offscreen`; `SetWindowSize(1020, 720)` в `init.go` (Q5 = б, ровно ×3). Проверка: AC-5.2, AC-5.3.
4. **Каркас света.** `lighting/sprite.go`, `light.go` (`falloff`, `coneFalloff`, `screenClip`), `map.go` (`NewMap`, комнаты, `Update`, `Draw` только с ambient, умножением и свечением). В `Init` — `Map` после игрока, в `Update` — `return` после рестарта и `Light.Update`. Тесты AC-2.1…2.4. Проверка: уровень равномерно тёмный, трассеры и искры яркие поверх.
5. **Статический свет.** `lightDraws` для Lamp, Neon и Window (без строба), `neonFlicker`, `scenes/level_scene/lights.go`, тесты AC-2.5, AC-3.2 и часть AC-3.1. Проверка: AC-2.6…2.8.
6. **Тревога.** `Alarm`, `SetAlarm`, `alarmPulse`, `ambientAt`, `beaconAngle`, `policeStrobe`, маяки и стробы в `lightDraws`, клавиша T. Тесты AC-4.1…4.3, остаток AC-3.1. Проверка: AC-4.4, AC-4.5.
7. **Динамический свет.** `State.Light`, фонарик в `newNpc`/`Update`/`TakeHit`, `Flash` (дуло, попадание, искры), тесты AC-3.3, AC-3.4. Проверка: AC-3.5.
8. **Ноги.** Заглушки `legs.png` (раздел 10), `objects/legs.go` и тесты AC-6.1, AC-6.2, поля и `Draw`/`Update` в `Player` и `Npc`. Проверка: AC-6.3…6.5.
9. **Финал кода.** Пройти все AC. Убедиться, что визуальных литералов вне `config` нет (AC-1.4, AC-8.1).
10. **Свет вокруг игрока (Q1 = б).** Поле `light *lighting.Light` в `Player`, круг `Lights.Player` (по умолчанию `Pal.LampCorridor`, R 40, I 0.3) следует за центром игрока — тот же механизм, что фонарик NPC. Тест: позиция света = центр игрока после `Update`. Проверка: игрок различим вне ламп.
11. **Арт** (основная сессия, `pixel-plugin`): по разделу 10, затем AC-7.1.

## 13. План тестов

Unit-тесты без рендера: в тестах не вызывать `ebiten.NewImage`, `LoadImage`, `DrawPost`, `Map.Draw`. Тесты лежат в том же пакете, табличные — как в части 1.

| Файл | Что покрыть |
|---|---|
| `config/palette_test.go` | синхронизация `Pal` ↔ `.gpl` (путь `../assets/palette/neon_night.gpl`); все цвета `Feel` и `Visual` из палитры; `Premul` |
| `lighting/light_test.go` | `falloff`, `coneFalloff`, `neonFlicker`, `policeStrobe`, `beaconAngle`, `alarmPulse`, `ambientAt`, `Alarm.Next`, `lightDraws` (Kind × Alarm × Off × nil Feel) |
| `lighting/map_test.go` | `RoomAt` (приоритет, границы), `screenClip`, жизненный цикл `Flash` и nil-safety, `SetAlarm` и счётчики `Update` |
| `lighting/sprite_test.go` | `radialPixels`/`conePixels`: центр, углы, premultiplied, пустая левая половина конуса |
| `lighting/post_test.go` | `postUniforms`: ключи, `BandY`, отключение строк при `ScanlinePeriod ≤ 1` |
| `objects/legs_test.go` | `stripFrames`, `walkFrame`, `turnTowards`, `legsStep` |
| `objects/npc_test.go` | + смертельный `TakeHit` гасит фонарик; NPC без фонарика не паникует |
| `scenes/level_scene/lights_test.go` | внешние комнаты не пересекают интерьеры office и vault; источник внутри своей `Room`; `Feel != nil` (кроме маяков) |

Интеграционные проверки ручные, по AC [Р]: обход уровня во всех трёх режимах тревоги, стрельба в темноте и у стен, убийства, 20 рестартов (тревога сбрасывается, нет утечек), меню.

## 14. Риски

- **Читаемость в темноте.** При ambient (30,16,56) розовый игрок вне света почти сливается с полом (~(30,4,47) на ~(12,6,34)). Расстановка 4.1 покрывает основные проходы, но не все места. Если мешает — Q1 или поднять `Ambient`.
- **Жёсткие края клипа в открытых стыках.** На стыках холла и северного коридора (столбец 10, строки 4–6) и на перекрытиях коридоров свет обрезается прямой линией. Радиусы подобраны так, чтобы у края оставалось ≤ ~15 % яркости. Дальше правится радиусами и позициями.
- **Скачок клипа у динамического света** в дверных проёмах — см. раздел 7.
- **8-битная карта света.** Перекрытия насыщаются в белый, на очень плавных градиентах возможен лёгкий бандинг. HDR не делаем.
- **Неосвещённые оверлеи.** Капли, пыль и искры не реагируют на свет и на пульсацию тревоги. Для искр это и нужно, для капель смягчено цветом (D10, Q2).
- **Нецелый масштаб окна.** 900×800 при логическом 340×240 даёт масштаб ≈ 2.65, поэтому строки развёртки могут рябить. Решения: `ScanlinePeriod = 3` или окно ×3 (Q5).
- **Ориентация и пивоты в арте.** Если ствол не в (28,8) или ступни смещены, вспышка и ноги «отъедут» от рисунка. Раздел 10 фиксирует это, AC-7.1 проверяет.
- **`ChangeScene` внутри `Update`.** Без `return` после рестарта код контроллера тронул бы свет новой сцены. Явно требуется в R4.
- **Эталон из глобальных правил** (microservices: тесты в `<пакет>/tests/`, внешний пакет, mockery) к игровому проекту не применим. Как и в части 1, тесты лежат в том же пакете. Это расхождение с эталоном зафиксировано.

## 15. Решения пользователя (2026-12-25)

- **Q1** — (б): слабый свет вокруг игрока, `Lights.Player`, шаг 10.
- **Q2** — (а): капли `{BloodDark, BloodDark, Blood}`, без нового кода. Если пятна окажутся слишком тёмными — вернуться к (б) отдельным решением.
- **Q3** — (а): меню тоже проходит через пост-эффект.
- **Q4** — (а): `lighting/post.go` и `lighting/shaders/post.go`.
- **Q5** — (б): окно 1020×720 (×3), сразу на шаге 3.
- **Q6** — T.
- **D1–D11** (раздел 3.2) одобрены.

Открытых вопросов нет. Любое структурное изменение сверх разделов 3 и 15 — только после согласования с пользователем.
