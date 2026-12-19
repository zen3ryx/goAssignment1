# DECISIONS

## 1. Map and slice

In `library/library.go`, every book has its own unique ID, so `Library` keeps books in `map[string]Book`. `AddBook`, `BorrowBook` and `ReturnBook` find a book at once with `l.books[id]`, and the order of books does not matter. In `bank/bank.go`, `BankAccount` keeps `transactions []Transaction`, because the history must keep the time order. Two operations can also be the same (for example, two deposits of 100), so they do not need a unique ID, and `Deposit` and `Withdraw` simply use `append`. If `Library` used a slice, every search and every duplicate check would need a loop. If `BankAccount` used a map, the history would lose its order and I would need to invent a key for each transaction.

## 2. Pointer receiver

One method that must have a pointer receiver is `Deposit` in `bank/bank.go`: `func (b *BankAccount) Deposit(amount float64) error`. With a value receiver (without `*`), Go passes a copy of `BankAccount` into the method. Updating `b.Balance` and appending to `b.transactions` only change that copy, so after `Deposit` finishes, the real balance stays 0.00 and the history stays empty. The code still compiles and prints "Deposit done." without any error. I checked it by temporarily removing the `*` from `Deposit`, running `go run .`, depositing 100, and checking Balance and History: the balance stayed 0.00 and the history was empty. After I put the `*` back, the balance became 100.00 and the deposit appeared in the history.

## 3. Two employee types in one map

In `company/company.go`, `Company` keeps `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` have their own `GetDetails()` method, so both match the `Employee` interface and fit in one map. In `ListEmployees`, the loop `for _, e := range c.employees` only calls `e.GetDetails()`. While the program runs, Go finds the real type inside `e` and runs the right method, so I do not need `if` or `switch`. In the `RunDemo` output, one line starts with "Full-time" and one line starts with "Part-time".

## 4. Change request: keep the order of books

I would add a new field `order []string` to the `Library` struct in `library/library.go`. A Go map has no fixed order, so `ListAvailableBooks` cannot use `l.books` to show books in the order they were added. In `AddBook`, after the duplicate check and `l.books[b.ID] = b`, I would add `l.order = append(l.order, b.ID)`. Then `ListAvailableBooks` would loop over `l.order`, take `book := l.books[id]`, and add it to the result only if `!book.IsBorrowed`. I keep the map `books`, because `BorrowBook` and `ReturnBook` still need to find a book by ID at once. These two methods do not change, because no book is deleted and only `IsBorrowed` changes.

## 5. Checkpoint

My reviewer Sabina passed all four official checks and marked all requirements as OK, so she found no bug in class. In my notes I marked `list` in `PrintAll` (`shapes/shapes.go`) as the least clear name, because it is too generic. After the checkpoint I renamed it to `shapeList`, and I fixed the typo `e3mployees` in `ListEmployees` (`company/company.go`). During the change race in class I also added the `Hexagon` struct with `Area` and `Perimeter` (I fixed a typo `Perimetr` to `Perimeter`) and added it to `PrintAll`. In the Recall part I wrote `transaction [Transaction]` instead of `transactions []Transaction`, so I checked the `BankAccount` struct again.

---

## Appendix: Checkpoint report

(мұнда автоматты checkpoint есебін қалдыр, өшірме)

## Checkpoint – week 2 practice, 19.12.2026

Zhursin, SE-2509. Reviewer: Sabina.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 1:03, 0 hint(s) – Zero sneaks in.
- Change race: Hexagon – 3/3 tests in 10:32.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: Library – clearly shows what the struct represents and matches the package name.
- The least clear name, and why: list in PrintAll (shapes.go) – too generic; shapeList would be clearer.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                  | Req. | Topic      | Result | My prediction                        | Did what A1 asks |
| --------------------- | ---- | ---------- | ------ | ------------------------------------ | ---------------- |
| 3-4-5                 | S2   | Interfaces | ✓      | Triangle area: 6.00 perimeter: 12.00 | –                |
| One loop, four shapes | S3   | Interfaces | ✓      | –                                    | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                           | Result |
| ------------------------------------------------------------------------------ | --------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transaction [Transaction]                           | ~      |
| The exact error message when you borrow a book that does not exist.            | book %s not found                                   | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, History              | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.") | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64, Value:Employee                         | ✓      |

### To revise before the Defence Quiz

- Slices and append – Lecture 1: `append` returns a new slice, so always assign it (e.g., `b.transactions = append(b.transactions, ...)`).
- Slice syntax and exact field names – slices use `[]Transaction` (not `[Transaction]`), and double-check plural names like `transactions` in `BankAccount`.
- Map iteration order and pointer receivers – Go maps have no fixed order, and methods that modify struct fields need a pointer receiver (e.g., `*BankAccount`).

### What I changed after the checkpoint

- Fixed the typo "e3mployees" in ListEmployees (company.go).
- Renamed the variable `list` to `shapeList` in PrintAll (shapes.go), because I marked it as the least clear name.
- Committed the Hexagon shape (shapes.go) that I wrote in the change race in class: it implements Shape and is printed in PrintAll.
- Updated the clearest and least clear name notes in this file.