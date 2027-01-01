---
title: "گزارش پروژه‌ی Mini-Git — صفحه‌ی آزمایشی"
lang: fa
dir: rtl
toc-title: "فهرست"
---

# تاریخچه به‌صورت گراف

هر Commit به والد خود اشاره می‌کند و تاریخچه یک گراف جهت‌دار بدون دور (DAG) است. هش کامل محتوای `hello` برابر `2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824` است و این هش باید وسط جمله‌ی فارسی درست شکسته شود و ترتیب نویسه‌هایش به هم نریزد.

## دستورها

| دستور | کار | هزینه‌ی زمان |
|---|---|---|
| `minigit log --order=topo` | نمایش تاریخچه، فرزند پیش از والد | `O(V log V + E)` |
| `minigit merge <branch>` | ادغام سه‌طرفه | وابسته به اندازه‌ی درخت‌ها |
| `minigit rev-list A..B` | Commitهای قابل دسترس از B و نه از A | `O(V + E)` |

## قطعه کد

```go
for head = 0; head < len(queue); head++ {
    c, err = src.Commit(queue[head]) // BFS
}
```

## نمودار ASCII

```text
*   9be41d2 (HEAD -> main) Merge feature into main
|\
| * 7a1c0ef (feature) Add login page
* | 4c9d1aa Fix typo
|/
* 1d3f5a8 Initial commit
```
