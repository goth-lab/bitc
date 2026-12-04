# Справочник стандартной библиотеки BIT-C (`STDLIB_REFERENCE.md`)

> [Read in English](../STDLIB_REFERENCE.md)

Стандартная библиотека BIT-C спроектирована как набор независимых, совместимых между собой «кирпичиков» без динамических аллокаций памяти (`malloc`) и чисел с плавающей точкой.

## Уровень 0: Тестирование и качество
* **`std/test.bc`** — базовые утверждения для юнит-тестов:
  * `assert_true(cond, step)` — проверка истинности условия.
  * `assert_eq(actual, expected, step)` / `assert_neq(...)` — строгое сравнение целых чисел.
  * `assert_popcount<N>(vec, expected_ones, step)` — проверка точного числа единиц в `bvec<N>`.

## Уровень 1: Системный фундамент (Управление ресурсами)
* **`std/sys.bc`** — низкоуровневый рантайм:
  * `rand_mask() -> bvec<64>`, `rand_mask256() -> bvec<256>` — генерация разреженных случайных гипервекторов.
  * `now_ns() -> int` — монотонный таймер в наносекундах для замеров реального времени.
  * `print_bench(id, iterations, elapsed_ns)` — целочисленный отчёт о задержке (`ns/op`) и пропускной способности (`M ops/sec`).
  * `save_raw(slot, ptr, bytes)` / `load_raw(...)` — сохранение и загрузка бинарных весов.
* **`std/mem.bc`** — детерминированная память без фрагментации:
  * `RingBuffer<T, Cap>` — кольцевой буфер (`push`, `push_overwrite`, `pop`, `len`, `is_full`).
  * `ByteArena<Cap>` — линейный аллокатор с 8-байтным выравниванием и мгновенным сбросом `reset()` за $O(1)$.
* **`std/tensor.bc`** — работа с данными без копирования:
  * `TensorView1D<T>` (`slice`) и `TensorView2D<T>` (`at`) — `zero-copy` представления массивов и матриц.
  * `quantize_i32_to_i8(src, dst, inv_scale_q16)` — целочисленное квантование в формате Q16.16.
  * `binarize_i8_to_bvec64(src, threshold)` — перевод тензора в 64-битный гипервектор.
* **`std/stream.bc`** — потоковые конвейеры:
  * `Channel<T, Cap>` — типизированный канал (`send`, `recv`, `close`) с политиками переполнения `stream_policy_reject()`, `stream_policy_drop_oldest()`, `stream_policy_drop_newest()`.
* **`std/io.bc`** — аппаратный и системный ввод-вывод:
  * `ByteStream<Cap>` — потоковый FIFO-буфер байтов (`write_bytes`, `read_bytes`) для UART/сенсоров и тестов.
  * `GpioPin` — безопасное управление цифровыми выводами (`init`, `write`, `read`) с защитой направления `INPUT`/`OUTPUT`.

## Уровень 2: Сенсорика и предобработка
* **`std/encode.bc`** — базовые кодировщики признаков:
  * `thermometer64(val) -> bvec<64>` — термометрическое кодирование показаний датчиков с сохранением локальности.
* **`std/vision.bc`** — компьютерное зрение без OpenCV и FPU:
  * `GrayImageView` — представление кадра с методом `crop(x, y, w, h)` за $O(1)$ без копирования пикселей.
  * `rgb888_to_gray(rgb, dst)` — целочисленная конвертация цвета ITU-R BT.601.
  * `encode_grid_16x16_bvec256(img, threshold)` — пространственное сжатие кадра в 256-битный гипервектор.
* **`std/audio.bc`** — обработка звука без FPU:
  * `AudioFrame16` — срез 16-битных PCM-сэмплов.
  * `audio_mean_abs(frame)`, `audio_vad(frame, threshold)` — детектор голосовой активности (VAD).
  * `audio_zcr_q16(frame)` — частота пересечения нуля в фиксированной точке Q16.16.
  * `encode_audio_64(frame)` — кодирование временного профиля энергии в `bvec<64>`.

## Уровень 3: Локальный инференс и постобработка
* **`std/learn.bc`** — дискретное обучение на устройстве:
  * `nudge<N>(&weight, input, wantFire, mask)` — стохастическая коррекция весов без `float` и градиентов.
* **`std/post.bc`** — фильтрация событий и детекций:
  * `BBox` и `bbox_iou_q16(a, b)` — расчёт пересечения прямоугольников (IoU) в фиксированной точке Q16.16.
  * `DebounceFilter` — фильтр дребезга с гистерезисом (`init`, `update`), защищающий роботов от ложных срабатываний.

## Уровень 4: Когнитивный слой и агенты
* **`std/flow.bc`** — оркестрация и маршрутизация:
  * `StateMachine<MaxRules>` — детерминированный конечный автомат (`add_rule`, `step`, `force_safe_stop`).
  * `IntentRouter256<MaxRoutes>` — семантический маршрутизатор команд на 256-битных гипервекторах (`register_route`, `route`).
* **`std/schema.bc`** — контракты данных и безопасный парсинг:
  * `SchemaValidator` — проверка диапазонов (`check_range`), обязательных полей (`check_required`) и плотности векторов (`check_density256`).
  * `parse_int_ascii(buf, len, &out)` — строгий парсер целых чисел из ASCII-буфера (замена небезопасного `atoi`).
* **`std/context.bc`** — управление памятью агента:
  * `ContextWindow<MaxTurns>` — окно контекста с жёстким бюджетом токенов, закреплением системной инструкции (`role_system()`) и ассоциативным поиском `recall_best(query)`.
* **`std/tools.bc`** — безопасность актуаторов и API:
  * `ToolRegistry<MaxTools>` — реестр инструментов с проверкой уровней допуска (`perm_read_only()`, `perm_actuator()`, `perm_network()`).
* **`std/reasoning.bc`** — паттерны рассуждений и консенсуса:
  * `vote_majority_int(candidates, count, &winner)` — мажоритарное голосование (Self-Consistency).
  * `bundle_bvec256(vectors, count)` — побитовое мажоритарное связывание зашумлённых гипервекторов.
