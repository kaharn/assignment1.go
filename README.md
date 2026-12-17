# Assignment 1 – Go Basics

## How to Run

From the `assignment1` directory:

```bash
go run .
```

## Sample Sessions

### Exercise 1: Library (`library/library.go`)

```text
=== Assignment 1 - Go Basics ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 1

=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Duplicate
Author: Someone
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
- [B1] The Go Programming Language by Donovan
> 0
```

### Exercise 2: Shapes (`shapes/shapes.go`)

```text
> 2

=== Shapes & Interfaces ===
shapes.Rectangle area: 12.00  perimeter: 14.00
shapes.Circle area: 3.14  perimeter: 6.28
shapes.Square area: 4.00  perimeter: 8.00
shapes.Triangle area: 6.00  perimeter: 12.00
```

### Exercise 3: Company (`company/company.go`)

```text
> 3

=== Company & Employees ===
Error adding ID 1: employee with ID 1 already exists

Employee list:
[Full-Time] ID: 1 | Name: Alice | Monthly Salary: 4500.00
[Part-Time] ID: 2 | Name: Bob | Hourly Rate: 25.00 | Hours: 80.0
```

Note: the order of the employee list may differ between runs (employees are stored in a map).

### Exercise 4: Bank (`bank/bank.go`)

```text
> 4

=== Bank Account ===
Account: KZ123456789 (Student)
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount to deposit: 0
Error: deposit amount must be greater than 0
> 1
Amount to deposit: 500
Deposited 500.00. New balance: 500.00
> 2
Amount to withdraw: 600
Error: insufficient funds: balance is 500.00, requested 600.00
> 2
Amount to withdraw: 150
Withdrew 150.00. New balance: 350.00
> 4
Transaction history:
1. Deposit: +500.00 (Balance: 500.00)
2. Withdraw: -150.00 (Balance: 350.00)
> 0
```
