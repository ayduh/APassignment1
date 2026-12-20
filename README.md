# Assignment 1 – Go Basics

Aidar Murat, SE - 2539. Advanced Programming 1.

One Go module with four packages: `library`, `shapes`, `company`, `bank`. Only `main.go` is `package main`.

## How to run

```
cd assignment1
go run .
go vet ./...
```

Top menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit.

## Sample sessions

Library (`1`):

```
=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

Shapes (`2`):

```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

Company (`3`):

```
Error: employee with ID 1 already exists
Full-time #1 Amina, monthly salary: 450000.00
Part-time #2 Timur, rate: 2500.00, hours: 60.0, pay: 150000.00
```

Bank (`4`):

```
Account number: 001
Holder name: Aidar
> 1
Amount: 0
Error: deposit must be greater than 0
> 1
Amount: 100
Deposited.
> 2
Amount: 150
Error: insufficient funds: balance 100.00, requested 150.00
> 4
1. deposit 100.00
```
