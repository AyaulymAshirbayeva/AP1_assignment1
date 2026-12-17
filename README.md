# AP1 Assignment 1 – Go Programming Basics

## Project Description

This project contains four exercises developed using the Go programming language. It demonstrates the use of packages, structs, functions, methods, interfaces, slices, maps, loops, conditionals, and error handling.

## Project Structure

```text
assignment1/
├── main.go
├── go.mod
├── library/
│   └── library.go
├── shapes/
│   └── shapes.go
├── company/
│   └── company.go
├── bank/
│   └── bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Requirements

- Go installed on your computer.
- Terminal or command-line interface.

## How to Run

1. Clone the repository:

```bash
git clone https://github.com/AyaulymAshirbayeva/AP1_assignment1.git
```

2. Navigate to the project directory:

```bash
cd AP1_assignment1
```

3. Run the application:

```bash
go run .
```

4. Select an exercise from the main menu.

To check the project:

```bash
go vet ./...
```

## Main Menu

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

## Exercise 1 – Library Management System

**Description:** Manages books using a map. Users can add books, borrow them, return them, and list available books.

**Sample Session:**

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 1

=== Library Menu ===
1. Add Book
2. Borrow Book
3. Return Book
4. List Available Books
0. Back
> 1

Enter Book ID: B001
Enter Title: Go Programming
Enter Author: John Doe
Book added successfully!

> 4
=== Available Books ===
ID: B1 | Title: 1984 | Author: George Orwell

> 0
Returning to Main Menu...
```

## Exercise 2 – Shapes and Interfaces

**Description:** Demonstrates interfaces and polymorphism. Rectangle, Circle, Square, and Triangle implement the Shape interface.

**Sample Session:**

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 2

Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

## Exercise 3 – Employee Management System

**Description:** Manages employees using an Employee interface and a map. Supports full-time and part-time employees and checks for duplicate IDs.

**Sample Session:**

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 3

Error: employee with ID 1 already exists

=== Employee List ===
Full-Time Employee | ID: 1 | Name: Alice | Monthly Salary: 500000.00
Part-Time Employee | ID: 2 | Name: Bob | Hourly Rate: 3000.00 | Hours Worked: 40.00 | Total Payment: 120000.00
```
#### Explanation:

The program first creates a company and adds two employees:

Alice, a full-time employee with ID 1.

Bob, a part-time employee with ID 2.

After that, the program intentionally attempts to add another employee named Charlie with ID 1. Since this ID already belongs to Alice, the AddEmployee() method detects the duplicate and returns an error.

This demonstrates that the program prevents employees with duplicate IDs from being added. The final employee list confirms that only Alice and Bob were successfully added.

## Exercise 4 – Bank Account Simulation

**Description:** Simulates a bank account. Users can deposit money, withdraw money, check their balance, and view transaction history.

**Sample Session:**

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 4

=== Bank Account Menu ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 1
Enter deposit amount: 1000
Deposit successful!

> 2
Enter withdrawal amount: 500
Withdrawal successful!

> 3
Current balance: 10500.00

> 4
=== Transaction History ===
1. Deposit: +1000.00
2. Withdrawal: -500.00

> 0
Returning to Main Menu...
```

## Notes

- Each exercise is implemented in a separate Go package.
- The application uses a single main menu to access all exercises.
- Invalid inputs and operations are handled using error checking.
- Bank transactions are stored in a slice.
- The project uses only the Go language features covered in the assignment.
