<div align="center">
  <h1>ATTEST</h1>
  <p><strong>Офлайновый проверяющий для платёжных цепочек PACT.</strong></p>
  <p>один статический бинарник · ноль зависимостей · fail-closed · без сети</p>
  <p>
    <a href="#запуск">Запуск</a> ·
    <a href="#что-проверяется">Что проверяется</a> ·
    <a href="#соответствие">Соответствие</a> ·
    <a href="https://github.com/Balanov/pact">Формат PACT</a> ·
    <a href="README.md">English</a>
  </p>
</div>

<div align="center">
  <p><strong>Чек — не доказательство. Доказательство — цепочка.</strong></p>
</div>

Цепочка PACT утверждает: этот оффер был выставлен, этот оффер был одобрен, этот коммит
произошёл ровно один раз, а этот чек закрывает именно тот коммит. `attest` проверяет утверждение
офлайн, за миллисекунды, и отказывает во всём, что доказать не удалось.

Это **независимая реализация** формата [PACT](https://github.com/Balanov/pact): без JavaScript,
без рантайма, без сети, без аккаунта. Один бинарник, один файл, один ответ.

PACT здесь — это Protocol for Agent-initiated Commerce Transactions, формат из [Balanov/pact](https://github.com/Balanov/pact), а не другой PACT от openpactprotocol.

## Запуск

```bash
go install github.com/Balanov/attest/cmd/attest@latest

attest verify trail.json
attest verify trail.json --policy policy.json --json
attest vectors
```

Коды возврата: `0` — подтверждено, `1` — отклонено, `2` — ошибка использования. Третьего
состояния нет: нечитаемая цепочка, неизвестный шаг и нарушение политики — это отказы.

## Что проверяется

У каждого отказа есть стабильный код, поэтому ответ проверяющего можно логировать и проверять:

```text
empty_trail · unknown_step_kind · digest_mismatch · chain_break · missing_consent
consent_not_bound_to_offer · receipt_without_commit · receipt_not_bound_to_commit
amount_mismatch · currency_mismatch · missing_idempotency_key · idempotency_reuse
offer_expired · consent_signature_invalid · policy_max_amount · policy_currency
policy_merchant_not_allowed · policy_missing_step
```

Политика задаётся проверяющим, а не цепочкой. Цепочка не может выдать себе разрешение.

## Соответствие

В `vectors/` лежат эталонные векторы из [PACT](https://github.com/Balanov/pact) — одна корректная
цепочка и четыре отклоняемые. Эта реализация прогоняет их без изменений:

```text
ok   valid
ok   expired
ok   tampered
ok   no-consent
ok   policy-violation
5 vectors, 0 failed
```

Векторы — это определение соответствия, а не примеры. Если ваша реализация с ними не согласна,
неправы не векторы.

## Почему вторая реализация

Формат, который читает только одна реализация, — это приватный протокол. PATCH намеренно
минимален: канонический JSON, SHA-256, четыре шага — и этот репозиторий существует, чтобы
доказать переносимость.

Сложность content-addressed формата не в хешировании, а в согласовании байтов. Канонический
JSON надо описать буквально: отсортированные ключи, без пробелов, UTF-8, целые числа без дробной
части, экспоненты без ведущего нуля. Две реализации, различающиеся в одном пункте, дают разные
дайджесты и молча отвергают чужие цепочки.

Поэтому этот порт — не украшение, а проверка: две независимые кодовые базы на двух языках,
побайтово согласные на одних и тех же документах.

## Границы

`attest` доказывает, что запись внутренне непротиворечива и разрешена. Он не доказывает, что
деньги списаны, что человек что-то одобрял, что товар доставлен.

- Чек — **не** доказательство расчёта.
- Ассершен провайдера — ссылка на внешние доказательства, а не сами доказательства.
- Дайджест связывает содержимое, **а не человека**.

## Лицензия

MIT, см. [LICENSE](LICENSE). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).
