# Спецификация стандартной библиотеки BIT-C (`SPECIFICATION.md` — v1.1)

> [Read in English](../SPECIFICATION.md)

## 1. Архитектурный манифест (100% Integer & Bitwise)

1. **Никаких `float` и GPU:** Типы с плавающей точкой (`f32`, `f64`) строго исключены. Масштабирование, пороги, геометрия IoU и частота сигнала реализованы на целочисленной арифметике с фиксированной точкой **`Q16.16`** (`>> 16`) и битовых векторах `bvec<N>`.
2. **Детерминированная память (без `malloc`):** Все структуры `std/` используют статические буферы фиксированной ёмкости (`Cap`, `MaxRules`, `MaxTurns`) или невладеющие `zero-copy` представления (`TensorView1D`, `GrayImageView`, `AudioFrame16`).
3. **Обработка ошибок без исключений:** Функции возвращают явные целочисленные статусы (`1`/`0` или отрицательные коды ошибок вроде `io_err_mode()`) либо заполняют состояние `SchemaValidator`.
4. **Doxygen и 100% покрытие тестами:** Все 16 модулей `std/*.bc` снабжены комментариями `///` и покрыты модульными тестами в `tests/*_test.bc`.

---

## 2. Реализованные модули (Уровни 0–4)

* **Уровень 0 (Качество):** `std/test.bc` (`assert_true`, `assert_eq`, `assert_neq`, `assert_popcount<N>`).
* **Уровень 1 (Системный фундамент):** `std/sys.bc` (`rand_mask`, `rand_mask256`, `now_ns`, `print_bench`, `save_raw`, `load_raw`), `std/mem.bc` (`RingBuffer<T, Cap>`, `ByteArena<Cap>`), `std/tensor.bc` (`TensorView1D<T>`, `TensorView2D<T>`, `quantize_i32_to_i8`, `binarize_i8_to_bvec64`), `std/stream.bc` (`Channel<T, Cap>` с политиками переполнения), `std/io.bc` (`ByteStream<Cap>`, `GpioPin`).
* **Уровень 2 (Сенсорика):** `std/encode.bc` (`thermometer64`), `std/vision.bc` (`GrayImageView.crop`, `rgb888_to_gray`, `encode_grid_16x16_bvec256`), `std/audio.bc` (`AudioFrame16`, `audio_mean_abs`, `audio_vad`, `audio_zcr_q16`, `encode_audio_64`).
* **Уровень 3 (Инференс и фильтрация):** `std/learn.bc` (`nudge<N>`), `std/post.bc` (`BBox`, `bbox_iou_q16`, `DebounceFilter`).
* **Уровень 4 (Когнитивный слой и агенты):** `std/flow.bc` (`StateMachine<MaxRules>`, `IntentRouter256<MaxRoutes>`), `std/schema.bc` (`SchemaValidator`, `parse_int_ascii`), `std/context.bc` (`ContextWindow<MaxTurns>`), `std/tools.bc` (`ToolRegistry<MaxTools>`), `std/reasoning.bc` (`vote_majority_int`, `bundle_bvec256`).

---

## 3. Матрица готовности (`v1.1`)

| Модуль | Уровень | Приоритет | Статус | Юнит-тесты |
| :--- | :--- | :--- | :---: | :--- |
| `std/test.bc` | 0. Качество | P0 | `[Done]` | `std/test.bc`, `tests/*_test.bc` |
| `std/sys.bc` | 1. Ядро | P0 | `[Done]` | `tests/sys_test.bc` |
| `std/mem.bc` | 1. Ядро | P0 | `[Done]` | `tests/mem_test.bc` |
| `std/tensor.bc` | 1. Ядро | P0 | `[Done]` | `tests/tensor_test.bc` |
| `std/stream.bc` | 1. Ядро | P1 | `[Done]` | `tests/stream_test.bc` |
| `std/io.bc` | 1. Ядро | P1 | `[Done]` | `tests/io_test.bc` |
| `std/encode.bc` | 2. Сенсоры | P0 | `[Done]` | `tests/encode_test.bc` |
| `std/vision.bc` | 2. Сенсоры | P2 | `[Done]` | `tests/edge_sensors_test.bc` |
| `std/audio.bc` | 2. Сенсоры | P2 | `[Done]` | `tests/edge_sensors_test.bc` |
| `std/learn.bc` | 3. Инференс | P0 | `[Done]` | `tests/learn_test.bc` |
| `std/post.bc` | 3. Инференс | P2 | `[Done]` | `tests/edge_sensors_test.bc` |
| `std/flow.bc` | 4. Когнитивный | P1 | `[Done]` | `tests/flow_test.bc` |
| `std/schema.bc` | 4. Когнитивный | P1 | `[Done]` | `tests/schema_test.bc` |
| `std/context.bc` | 4. Когнитивный | P2 | `[Done]` | `tests/context_test.bc` |
| `std/tools.bc` | 4. Когнитивный | P2 | `[Done]` | `tests/agent_primitives_test.bc` |
| `std/reasoning.bc` | 4. Когнитивный | P3 | `[Done]` | `tests/agent_primitives_test.bc` |
