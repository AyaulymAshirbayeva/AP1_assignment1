## Checkpoint – week 2 practice, 19.12.2026

Ayaulym, SE-2507. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 5 card(s) (✓ 4, ~ 0, ✗ 1), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Withdrawal limit – 3/3 tests in 1:15.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                                                                                                                                             |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1   | go run, menu, go vet | Passed | I ran go run . and checked every item of the menu (Library, Shapes, Company, Bank). They all worked correctly. I selected 0 to exit the program. Then i ran go vet ./... and it showed no warnings.                                                                                              |
| 2   | Library errors       | Passed | I added a book with ID B1 and then tried to add another book with same ID. The program showed and error saying book with this ID already exists. Then I tried to borrow a book with ID X9 that doesn't exist and program displayed error saying the book with such ID is not found.              |
| 3   | Shapes 3-4-5         | Passed | I chose Shapes option and checked 3-4-5 triangle. It displayed triange's area of 6.00 and a perimeter of 12.00 as expected.                                                                                                                                                                      |
| 4   | Bank edge cases      | Passed | I tried to deposit 0 and program refused the operation saying that deposit amount must be greater than 0. Then i deposited 100 successfully and tried to withdraw 150, but program refused with message 'insufficient funds'. The transaction history showed only one transcation: Deposit +100. |

- The clearest name, and why: ListAvailableBooks because it's clear that this function does and what kind of books it returns.
- The least clear name, and why: Probably b because it does not explain what variable it represents without looking at the code. Name like "book" would be clearer.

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

| Card                     | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                      | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------- |
| Same list twice?         | L6   | Maps                  | ✗      | ID: B1 / Title: 1984 / Author: George Orwell ID: B2 / Title: Pride and Prejudice / Author: Jane Austen ID: B3 / Title: Anna Karenina / Author: Leo Tolstoy ID: B4 / Title: Captain's daughter / Author: Alexander Pushkin                                                            | yes              |
| go vet                   | P2   | Packages and names    | ✓      | I predict that go vet ./... will not print anything because my project does not have any suspicious code or errors                                                                                                                                                                   | yes              |
| A book that is not there | L4   | Errors and edge cases | ✓      | I predict that when i try to borrow a book with ID X9 that doesn't exist in library, it will print error "Book X9 is not found" or something similar to this. If i try to return an existing book that has not been borrowed, it most likely will print "Book (ID) is not borrowed". | yes              |
| Remove one star          | B2   | Pointer receivers     | ✓      | I predict that if i remove the * which is the pointer, the method will work with a copy of BankAccount and it also means that deposit will not modify the original account balance.                                                                                                  | yes              |
| Same employee twice      | C4   | Maps                  | ✓      | I predict that if i try to add an employee with ID 1 for second time, it will print "employee with ID 1 already exists". The key type of my company map is uint64 and value type is Employee.                                                                                        | yes              |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                                                                                                                                                | What I saw                                                                                                                                                                                                                                                                                                                                              | Result |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Borrowed but not saved | I predict that if i remove that line of code, the program will still print "Book borrowed", but book will not be actually marked as borrowed. This will happen because code will only change the copy of the book, not the book stored in map. So if i choose "List available", the book will still appear in the list of available books. | My forecast was correct. After removing that line of code, the program still printed "Book borrowed", but still showed it in the available book list. This happened because the change was not saved to the map. The go vet ./... command showed no warnings.                                                                                           | ✓      |
| Circle confusion       | I predict that if i replace circle's area formula with the perimeter formula, it will display circle's perimeter instead of its actual area. I will see this when i choose the "Shapes" option from the menu.                                                                                                                              | My forecast was right. After changing the formula, program showed 6.28 in both circle area and perimeter. The go vet ./... showed no warnings again.                                                                                                                                                                                                    | ✓      |
| Deposit loses its star | I predict that after removing * (pointer), the program will print that deposit was successful, but account balance will remain unchanged. I will see this when I choose Deposit in Bank option and then check balance using Balance option.                                                                                                | My forecast was correct. After changing the Deposit() method to a value receiver, I deposited 50, but the balance remained 10000 instead of increasing to 10050. The program did display a message of successful deposit, but did not change account balance because method changed only the copy of the account. Again, go vet ./... returned nothing. | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                     | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                                                                         | ✓      |
| The exact error message when you borrow a book that does not exist.            | book (ID) not found                                                                                           | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit(), Withdraw(), GetBalance(), ShowTransactions()                                                       | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | It uses a type switch (switch shape.(type)) to find out which shape it is. Then fmt.Printf() prints its name. | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee                                                                                           | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

Removed unnecessary imports and artificial error references.
Changed the initial bank balance from 10000 to 0.