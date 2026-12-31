# درایور بازپخش (C-02)

`Replay` تابع `ThreeWay` را اجرا می‌کند. در صورت تعارض خطا برمی‌گرداند و چیزی نوشته نمی‌شود.

## امضای پیشنهادی (نیازمند توافق با A)

- `Replay(command string, base, ours, theirs object.Snapshot) (object.Snapshot, error)`
  - خطای تعارض با `object.Conflict(command, paths)` ساخته می‌شود.
- `NewCommit(r, snap, parents, message) (object.Hash, error)`
  - درخت را با `BuildTree` می‌سازد و نویسنده و زمان را از محیط می‌خواند.
  - شاخه و HEAD را تغییر نمی‌دهد.

## ورودی‌های هر دستور

| دستور | base | ours | theirs | والدهای Commit | پیام |
|---|---|---|---|---|---|
| merge | Merge Base | HEAD | شاخه‌ی دیگر | HEAD، شاخه‌ی دیگر | `Merge <other> into <current>` |
| merge --squash | Merge Base | HEAD | شاخه‌ی دیگر | بدون Commit | - |
| cherry-pick C | والد C | HEAD | C | HEAD | پیام C |
| revert C | C | HEAD | والد C | HEAD | `Revert <پیام C>` |
| rebase (هر c) | والد c | آخرین Commit بازپخش‌شده | c | آخرین Commit بازپخش‌شده | پیام c |
| stash pop | پایه‌ی stash | HEAD | Snapshot stash | بدون Commit | - |

## قواعد

- والدِ Commit ریشه، Snapshot تهی است.
- ترتیب: Plan، Verify، Apply؛ شاخه یا HEAD در آخر نوشته می‌شود.
- cherry-pick و revert با نتیجه‌ی برابر HEAD، Commit نمی‌سازند.
- rebase از Commit بدون تغییر رد می‌شود و در اولین تعارض کامل متوقف می‌شود.
- stash pop در صورت تعارض، ورودی را در پشته نگه می‌دارد.
