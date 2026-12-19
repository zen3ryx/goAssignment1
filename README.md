# Assignment 1 – Go Basics

A Go module with four small packages: `library`, `shapes`, `company` and `bank`.
`main.go` shows a top-level menu where you choose which exercise to run.

## How to run

```
go run .
```

Main menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit.
Check the code with `go vet ./...` and `gofmt -l .`.

## Sample sessions

### 1. Library

```
Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: Abay Zholy
Author: M.Auezov
Book added.

> 1
ID: B1
Title: Abayu Zholy
Author: M.Auezov
Error: book with ID B1 already exists

> 2
ID: B7
Error: book B7 not found
```

### 2. Shapes

```
1 Library  2 Shapes  3 Company  4 Bank  0 Exit
> 2
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
Hexagon area: 10.39 perimeter: 12.00
```

### 3. Company

`<nil>` means "no error". The order of employees can change between runs,
because a Go map has no fixed order.

```
1 Library  2 Shapes  3 Company  4 Bank  0 Exit
> 3
<nil>
<nil>
employee with ID 1 already exists

Employees:
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Daulet | Rate: 2500.00 | Hours: 60.0 | Pay: 150000.00
```

### 4. Bank

```
Bank
1. Deposit  2. Withdraw  3. Balance  4. History  0. Back
> 1
Amount: 100
Deposit done.

> 2
Amount: 500
Error: insufficient funds: balance 100.00, requested 500.00

> 2
Amount: 30
Withdraw done.

> 3
Balance: 70.00

> 4
1. deposit 100.00
2. withdraw 30.00
```

Only successful operations are saved in the history.