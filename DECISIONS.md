## Checkpoint – week 2 practice, 20.12.2026

dsd, dsd. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 4 card(s) (✓ 3, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                   |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | Works                                                                                                                  |
| 2   | Library errors       | Passed | Error: book with ID B1 already exists and Error: book X9 not found                                                     |
| 3   | Shapes 3-4-5         | Passed | Triangle area: 6.00 perimeter: 12.00                                                                                   |
| 4   | Bank edge cases      | Passed | Amount: 100 Deposited. -> Amount: 150 Error: insufficient funds: balance 100.00, requested 150.00 -> 1. deposit 100.00 |

- The clearest name, and why: 'Deposit' literally says we are depositing money.
- The least clear name, and why: 'GetDetails' in company.go. It can kind of confuse whether we are checking empolyees info or company info.

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                                                                       |
| --- | --------------------------------------------------------------------------------- | ------- | -------------------------------------------------------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                                                                          |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                                                                          |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                                                                          |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                                                                          |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                                                                          |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                                                                          |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                                                                          |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | Problem | didn't add checker for book being borrowed before appending into available |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                                                                          |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                                                                          |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                                                                          |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                                                                          |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                                                                          |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                                                                          |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                                                                          |
| C4  | AddEmployee refuses a duplicate ID                                                | OK      | –                                                                          |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                                                                          |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                                                                          |
| B2  | Deposit refuses 0 and negative amounts                                            | OK      | –                                                                          |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK      | –                                                                          |
| B4  | GetBalance() returns the balance                                                  | OK      | –                                                                          |
| B5  | Only successful operations go into the history                                    | OK      | –                                                                          |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                                                                          |

### Fix before Sunday 23:59

- [x] L6 – didn't add checker for book being borrowed before appending into available _(Self-check)_

### Ping-pong cards I answered

| Card             | Req. | Topic                 | Result | My prediction                                                        | Did what A1 asks |
| ---------------- | ---- | --------------------- | ------ | -------------------------------------------------------------------- | ---------------- |
| 3-4-5            | S2   | Interfaces            | ~      | 6                                                                    | yes              |
| go vet           | P2   | Packages and names    | ✓      | main.go:19:15: fmt.Printf format %d has arg "x" of wrong type string | yes              |
| Zero and minus   | B2   | Errors and edge cases | ✓      | Error: deposit must be greater than 0                                | yes              |
| Same list twice? | L6   | Maps                  | ✓      | Function itself returns randomly but menu sorts it to look ordered   | yes              |

### Bug forecast – on my own

| Bug              | My forecast                                              | What I saw                                                                                                                             | Result |
| ---------------- | -------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Zero sneaks in   | It will "deposit" 0.                                     | It output "Deposited." go vet ./... didn't say anything                                                                                | ✓      |
| Circle confusion | For circle radius 1 result will change from 3.14 to 6.28 | Before: Circle area: 3.14 perimeter: 6.28 After Circle area: 6.28 perimeter: 6.28                                                      | ✓      |
| History lies     | It should work similarly                                 | 1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back > 2 Amount: 1 Error: insufficient funds: balance 0.00, requested 1.00 | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                      | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transactions                                    | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error: book B1 not found                                       | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance                                  | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Rectangle area: `number` perimeter: `number` Circle area: .... | ✗      |
| Key type and value type of the map in Company.                                 | uint64 Employee                                                | ✓      |

### To revise before the Defence Quiz

- Interfaces – Lecture 2: implicit interfaces, the call goes to the stored concrete type.

### What I changed after the checkpoint

Added checker so ListAvaialbleBooks doesn't show borrowed books.

# DECISIONS

1. `Library.books` is a `map[string]Book` in `library/library.go`, because `BorrowBook`, `ReturnBook` and the duplicate check in `AddBook` all look a book up by ID, and a map does it in one step with the comma-ok form. `BankAccount.Transactions` is a `[]Transaction` in `bank/bank.go`, because history is a sequence: the order of operations matters and repeated amounts are fine. With a slice in the library, `BorrowBook` would need a loop over all books. With a map in the bank, the history would lose its order.

2. `BankAccount.Deposit` must have a pointer receiver (`func (a *BankAccount) Deposit`). I removed the `*` on a copy of the project: the menu still printed "Deposited.", but `GetBalance` showed 0.00, because the method changed a copy of the account. `Library.AddBook` still worked without `*`, because the copy shares the same map; it would break only if the method replaced the map or changed a plain field.

3. `Company.employees` is `map[uint64]Employee`, and `Employee` only has `GetDetails() string`. In `ListEmployees` I call `c.employees[id].GetDetails()`, and Go calls the method of the concrete type stored in the interface: `FullTimeEmployee` or `PartTimeEmployee` in `company/company.go`. The loop never needs to know which type it is.