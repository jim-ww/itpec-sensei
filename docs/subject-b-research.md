# Subject B research (new format)

Raw findings from reading every new-format FE Subject B question in the bank
(question images in `.data-archive/data.tar.gz`, answers/topics in
`data/questions/*.json`, tags in `pdfparse/tags.json`). Input for
[generated-subject-b.md](generated-subject-b.md).

## Which exams are new-format

| Exam | Format | Evidence |
|---|---|---|
| 2018A … 2023B `_FE-PM` | old | 8 questions, 150 min, sub-questions with one answer group per blank (`[{sq,bq,answer}]`), long case studies. 2023B q1 checked: Diffie-Hellman case study with Subquestion 1/2. Topic in bank: all `Uncategorized`. |
| 2024A, 2024B, 2025A, 2025B, 2026A `_FE-B` | new | 20 questions, 100 min, one answer letter each, `○` pseudocode. |

No 2023 exam is new-format. 100 new-format questions total (2026A is in the
bank JSON and archive but has no explanations yet).

Split is identical in all 5 exams: **Q1–Q16 code (algorithms and
programming), Q17–Q20 information security**. 5 minutes per question.

## Code questions (80)

### Topics (sensei `explanation.topic`, code only)

| Topic | Count |
|---|---|
| Math & Numbers | 25 |
| Array Manipulation | 14 |
| String Processing | 10 |
| Stack | 6 |
| Linked List | 6 |
| Math & Data Science | 5 |
| Sorting | 4 |
| Binary Search Tree | 4 |
| Graph Traversal | 2 |
| Recursion | 2 |
| OOP & Inheritance | 1 |
| Queue | 1 |

Security questions all use `Security Scenarios`. Tags are fine-grained
(`modulo-arithmetic`, `linked-list`, `stack`, `string-processing`,
`digit-manipulation`, `bitwise-operations`, `vector-similarity`,
`statistics-calculation`, `text-mining`, `taylor-series`, `hash-table`,
`counting-sort`, …); full list via `itpec-sensei tags`.

Slot layout is stable across exams (topic per question number):

| Slot | Typical content | Seen |
|---|---|---|
| Q1–Q3 | if/elseif, boolean conditions, simple loops over an array, pure trace of a few assignments | grade table, ticket price, even numbers, leap year, perfect number, sum of evens, mode, 2nd largest |
| Q4–Q6 | integer arithmetic: digits (mod 10 / integer part of ÷10), base conversion, primes, time conversion, formulas with pow/sqrt, bitwise | sumDigits, reverse digits, binary→decimal, prime factors, quadratic roots, Gray code, popcount |
| Q7 | recursion or call order | Fibonacci, LCS, binary search call count, reverse list, linear search, proc1/2/3 |
| Q8 | stack or queue implemented on an array, or used via a class API | push/pop with index/tos, priority queue, circular queue |
| Q9 | tree or graph traversal | preorder with stack, DFS, BFS, same-tree, perfect binary tree |
| Q10 | linked list (singly, doubly, circular) with class table | insert at tail/position/after value, delete last, merge sorted |
| Q11 | sorting | selection, insertion, bubble with early stop, counting sort |
| Q12–Q13 | string / char-array algorithms, searching, hashing | palindrome (×2), Hamming (×2), substring, isomorphic, brackets, hash probing, max subarray, BST remove, email extraction |
| Q14–Q16 | applied math / data science with a formula in the stem | cosine/Minkowski/Manhattan/Jaccard, quantiles, percentile, Markov chain, Maclaurin sin/cos, n-grams, IDF, bag of words, Monte Carlo, magic square, UTF-8 |

### Question types

| Type | Count | Notes |
|---|---|---|
| Fill blanks in the program | 66 | blank is an expression, condition, operator, loop bound, argument, LHS of an assignment, a whole statement, or a 2-line statement block |
| Value derived by running (blank in the description) | 13 | output order, return value(s) of given calls, final array contents, "the number of times the string “call” is output", output of an OOP script, return values of a function with a "specification bug" |
| Computation without a program | 1 | 2026A q15 bag-of-words vectors |
| Mixed (one blank in description, one in program) | (1, counted above) | 2025A q11 counting sort |

Not seen in the bank: "which change fixes the bug", "how many times line N
runs" (only via counting output lines), "value of variable after
execution" as a separate type (covered by output/return-value questions).

Blanks per question: 1 blank 22, 2 blanks 43, 3 blanks 15. One blank can
appear in several places (2024A q1, q9, q11; 2024B q4; 2026A q16).

### Answer options

| Options | Code | Security |
|---|---|---|
| 4 | 18 | 2 |
| 5 | 2 | 1 |
| 6 | 22 | 12 |
| 7 | 2 | 0 |
| 8 | 24 | 1 |
| 9 | 9 | 4 |
| 10 | 3 | 0 |

Structure:

- Multi-blank answer groups are a table `| | A | B | C |` with rows a), b), …
  built as a Cartesian product of per-blank candidates in a fixed order
  (2×2=4, 3×2=6, 2×2×2=8, 3×3=9, 2×5=10), sometimes a hand-picked subset
  (2024B q1, q7: 6 rows of 9 possible).
- Single-blank groups are a list, laid out in 2–4 columns
  (`a) i ÷ 2 = 0    b) i ÷ 2 ≠ 0`).
- Trace answers list values (`a) 0.1 … j) 1.0`), sequences
  (`"J", "M", "F", "K", "E", "L"`), tuples (`(14, 6)`), or numbered output
  listings `(1)…(4)` referenced by `a) (1)`.
- Letters a…j; correct letters across 100 questions: c 21, b 15, d 14,
  e 12, f 12, a 10, h 6, i 5, g 5 (no visible bias beyond option count).

Distractor patterns (most frequent first):

1. Off-by-one in bounds/indices: `i` / `i + 1`, `length - n` / `length - n + 1`,
   `j` / `j - 1`, `n - 1` / `n`, `seqlen ± 1`, loop bound 2/3/4 for a matrix power.
2. Comparison variants: `<` `≤` `>` `≥` `=`; `=` vs `≠`; `is undefined` vs `is not undefined`.
3. `and` vs `or`.
4. Swapped operands/arguments: `pow(product, 1 ÷ n)` vs `pow(1 ÷ n, product)`,
   `P[1,2]` vs `P[2,1]`, `dmat[i, k] × pmat[k, j]` vs `dmat[k, i] × pmat[j, k]`.
5. Swapped values between blanks (B = "P", C = "F" vs B = "F", C = "P").
6. Wrong variable: `cnt` vs `i`, `num` (consumed) vs `n`, `head.next` vs `head.next.next`, `prev` vs `listHead`.
7. Order of two statements in a block (update pointer before vs after access).
8. `÷` vs `mod`, `integer part of (x ÷ 10)` vs `x mod 10`.
9. Increment direction (`i ← i + 1` vs `i ← i - 1`).
10. Wrong operator family: `&` vs `|`, `<<` vs `>>`, `+` vs `×`, `^`.
11. For trace questions: results of a common misconception (LIFO instead of
    FIFO tie-breaking, DFS order for BFS, ignoring a statement, elseif read
    as separate if, wrong subclass method).

### Wording (English, verbatim templates)

Instruction line (always first, bold "Qn."):

- `From the answer group below, select the correct answer to be inserted into [ ] in the program.`
- `From the answer group below, select the correct combination of answers to be inserted into [A] and [B] in the program.`
- `… into [A] through [C] in the program.`
- `… in the description.` (trace types)
- `… into [A] in the description and [B] in the program.`
- `… The same answer goes into both blanks [ ].`
- suffix: `Here, the array index starts at 1.` / `Here, the array indexes start at 1.` / `… starts at 0.`

Stem sentences:

- `The function X receives … as an argument and returns …` / `The procedure X … outputs …`
- `For example, when the function X is called as X(…), the return value is 5.` / `For instance, …`
- `When the procedure is called as traverse(1), the output is in the order [ ].`
- `When the program is executed, the output is “[ ]”.`
- `When the function binarySearch is called as …, the number of times the string “call” is output is [ ].`
- `Note that division is performed for data type integer, that is, a ÷ b is the quotient of a divided by b.` / `In the program, division is performed in data type real.`
- `In the program, areas outside of the array must not be referenced.`
- `… and the undefined value must not be appended to a string.`
- `The procedure should use the minimum number of iterations for any number of characters in the string.`
- `Here, pow(x, y) function returns a real value by raising x to the power of y.`
- `The table shows the description of the class Node. The Node-type variable holds a reference to an instance of the class Node.`
- `Remember that in the circular linked list the last element points to the listHead. Here, if the list is empty, listHead is set to undefined.`
- `Note that the function has a specification bug.`

Layout: stem paragraphs → optional table/figure with caption (`Table …`,
`Figure …`) → `[Program]` → monospace program → `Answer group`.

### Class and structure presentation

- Member variables: table `Member variable | Type | Description`, caption
  `Table Explanation of the member variables of the class ListNode` or
  `Figure Class ListElement`.
- Constructors: table `Constructor | Description`
  (`ListElement(integer: newItem) | Initialize the member variable val with the argument newItem.`).
- Methods of library-like classes (Stack, Queue, PrioQueue): table
  `Method | Return value | Description` (`None` for procedures). Their
  implementation is never shown.
- Built-in functions: table `Function | Return value | Description`
  (`split(string: str) | string [] | Returns the words …`, `log(real: x)`,
  `pow`, `max`, `findSubstring`, `getChar`, `length`), or a sentence
  (`The function abs(x) returns the absolute value of x`), or a `//` comment
  (`// floor returns the closest integer less than or equal to …`).
- Operators not in the base notation get a table (`Operator | Name`: `& | ^ << >>`).
- Inheritance: two class figures, "The class Cuboid is a subclass of the class Rectangle", super constructor described in the constructor row.
- Other tables: example calls (`Function call | Return value`, `s1 | s2 | Return value`), variable definitions (`Variable | Explanation`), lookup tables (score → grade).
- Figures: graph (5 vertices, drawn), BST before/after, array cells with shading, queue state per operation, matrix with row/column labels, magic square with arrow sums, UTF-8 bit pattern, formulas (fractions, Σ, √, superscripts).

### Size

- Program length 3–45 lines, typically 10–25.
- Functions per program: 1 in most; 2–4 for stack/queue (push/pop/empty/full),
  helpers (division/modulus, max, getHeight/getSize, is_opening_bracket),
  call-order questions. 8 programs are a top-level script without `○`.
- Inputs: arrays of 4–11 elements, 3×3 or 2×2 matrices, graphs with 5
  vertices, trees with ≤ 7 nodes, strings ≤ 10 characters, integers < 100000,
  traces of ≤ ~15 steps.

### Notation seen that `pseudo` does not support yet

| Notation | Where |
|---|---|
| `pow`, `sqrt`, `abs`, `floor`, `log`, `split`, `length`, `getChar`, `findSubstring`, `max`, `random_int` as built-ins | many (often only described in a table) |
| `square root of x`, `integer part of the square root of n`, `absolute value of x`, `x raised to the power of (2 × n)`, `squared`, `x²`, `xᵏ`, `1×10⁻⁷`, `π`, `-∞`, `7FF(16)` hex | 2024A q14,q16; 2024B q3; 2025A q14; 2025B q5; 2026A q16 |
| bitwise `& | ^ << >>`, `bit8` / `8-bit` type, binary literals `00001100` | 2024A q6, 2025A q6 |
| array index starting at 0 | 2025A q11, 2025B q16, 2026A q8 |
| `swap A[k] and A[k - 1]`, `swap the values of a and b` | 2024B q11, 2025B q11 |
| labelled loops `// α` + `exit the for block marked α`, `exit the for block`, `break`, `while (true)`, bare `return` | 2025B q3, q5, q15, q16; 2024B q12; 2026A q13 |
| `{100 undefined}`, `{n zeros}`, `{M zeros}`, `{Elements comprising 1000 {undefined}}` (capital E) | 2024B q13, 2025A q8, 2025B q8, 2026A q8,q11,q14 |
| `prepend x to s`, `append v to outputStr` (string), `add the return value of f(…) to the end of a`, `x exists in a` | 2025A q8, 2024B q14, 2026A q13 |
| `for (c in expr)` (no `each`), `for (chars in brackets)` | 2024A q13 (supported) |
| class inheritance, method override, super constructor | 2025B q6 |
| prose initialisers (`the root node of BST on the left side of the figure`, `{alphanumeric characters, ".", "_", "-"}`) | 2025B q13, 2026A q13 |
| exam typos: `=` for `←`, `Integer []`, `Index`, `integer M` (no colon) | 2024B q11,q16; 2026A q7,q11 |

Generated questions can avoid unsupported notation at first; the
design doc lists which items to add to `pseudo`.

### What makes code questions hard

- Three interdependent blanks where each candidate is plausible alone.
- A blank that is a 2-line block whose order matters (stack pop).
- Constraints stated only in prose (no out-of-range access, minimum
  iterations, no `undefined` appended); several options give the right
  answer on the stated example but break a constraint (2024A q12, q8).
- Formula translation: series term recurrence (`- vn × x² ÷ ((k - 1) × k)`),
  matrix power loop bound, IDF/percentile formulas, UTF-8 bit layout.
- Recursion with two recursive calls (LCS, merge, same-tree).
- Classes given only as tables; semantics inferred from descriptions.
- Long traces (priority queue with FIFO ties, BFS, quantiles) with
  distractors equal to common mis-traces.
- Domain knowledge in the stem (Markov chains, Gray code, Maclaurin,
  Minkowski, Jaccard, Craps, UTF-8).
- 0-based arrays appearing suddenly after 15 1-based questions.

Easy end: Q1–Q3 (single condition, 2×2 options).

### Per-question list

`blanks / options / answer`; T = value derived by running; ★ in
`pseudo/testdata`.

| Q | 2024A | 2024B | 2025A | 2025B | 2026A |
|---|---|---|---|---|---|
| 1 | grade table if/elseif 3/6/e | Markov bicycles 2D matrix 2/6/a | leap year 3/8/f | sum of evens while 2/4/a | T trace assignments 1/6/c |
| 2 | ticket and/or 1/4/d | coupon mod 2/9/g | perfect number 2/4/d | mode 2/8/c | T buggy grade f(…) values 3/6/c |
| 3 | even numbers mod 1/6/c | 2nd largest, statement blank 2/8/f | T GCD subtraction output listing 1/4/b | subarray sum, labelled exit 2/9/b | Manhattan distance statement 1/4/b |
| 4 | sumDigits 2/8/b | primeFactors do-while 2/4/c | binary digits → value 2/8/g | reverse digits 3/8/g | Harshad number 3/6/f |
| 5 | seconds → h,m,s 2/6/d | geometric mean pow 2/4/b | (√x+√y)² pow 1/6/a | first N primes 2/4/c | T call order proc1–3 1/8/e |
| 6 | popcount bitwise 1/6/a | quadratic roots 3/8/h | Gray code bitwise 2/9/h | T OOP inheritance output 1/6/e | complex roots 2/4/d |
| 7 | Fibonacci recursive 2/9/i | LCS recursive 2/6/c | T binary search "call" count 1/7/b ★ | reverse list recursive 2/5/a | linear search recursive 2/9/d |
| 8 | stack array 3/8/b ★ | T priority queue order 1/4/c ★ | string reverse via stack, 2-line block 2/8/f | stack tos, 2-line block 2/8/b | circular queue, 0-based 2/8/e |
| 9 | preorder with stack 3/4/b | T DFS order 1/4/b ★ | same tree and/or 3/4/c ★ | T BFS order with Queue API 1/6/c ★ | perfect binary tree 2/9/b |
| 10 | circular list insert 2/4/b ★ | list insert at pos 1/6/e | doubly list deleteLast 2/6/e | list insertAfter 2/10/d | merge sorted lists 3/8/c |
| 11 | selection sort 3/8/e ★ | insertion sort swap 2/6/f | counting sort, 0-based, mixed 2/9/g | bubble early stop 2/4/a | counting sort 2/6/d |
| 12 | palindrome min iterations 1/5/b ★ | palindrome char array 2/8/b | Hamming char arrays 1/8/h | substring 2/6/e | isomorphic 2/4/b |
| 13 | brackets with Stack API 3/8/h | hash linear probing 2/8/e ★ | max subarray 2/6/c ★ | BST remove 3/8/h | extract emails, loop header blank 1/4/a |
| 14 | T cosine similarity value 1/10/i | T quantiles return value 1/8/e | cosine Maclaurin 2/6/f | magic square 1/4/d | percentile 2/6/f |
| 15 | n-grams split 2/9/i | Markov matrix power 2/6/a | T Minkowski values 2/8/f | IDF log split 2/8/f | bag of words, no program 2/9/i |
| 16 | sin Maclaurin 2/10/h | Hamming different lengths 3/8/d | Craps Monte Carlo random_int 3/8/c | Jaccard, 0-based 1/7/c | UTF-8 encode, same blank ×2 1/6/c |

## Security questions (20)

### Themes

| Exam | Q17 | Q18 | Q19 | Q20 |
|---|---|---|---|---|
| 2024A | phishing email (attack name + vector) | PKI: which key in each action (table with blanks) | credential stuffing + SQL injection → 2FA + WAF | zone-based firewall DMZ/PUBLIC/PRIVATE (topology diagram) |
| 2024B | ransomware response: prevention/data protection measures | password entropy ⌊L × log₂R⌋ (calculation) | RSA sign then encrypt (whose key) | requirements → PKI + WAF |
| 2025A | social engineering + password guessing countermeasures | hybrid encryption in file transfer (sequence diagram) | internal documents leaked to public dir → prevention + detection | credential stuffing logs → MFA + location alerts |
| 2025B | superuser mistake → restore from backups + least privilege | patch management rule under constraints + WAF | hybrid encryption, whose public key | API key in public repo → secret scanning + rotation |
| 2026A | classify auth log patterns (brute force / credential stuffing) | access-rights matrix (least privilege) | SQL injection `admin' --` results table | API token storage: pick architecture (5 diagrams) |

Recurring themes (a question can have several): choosing countermeasures
as prevention vs detection vs recovery (~8), authentication and passwords
(~7), cryptography/PKI/keys (5), web app attacks and WAF (~5), access
control/least privilege (3), secrets management (2), social
engineering/phishing (2), network zones (1).

### Structure

- Company named by a letter (Company S, X, Y, Z, P, Q, R, V, A) and staff as
  `Mr. T`, `Ms. A`, `Mr. K`; neutral business setting (e-commerce, trading,
  software, university lab).
- Narrative 1–4 paragraphs, often followed by a dash- or bullet-list of
  requirements / findings / considerations, sometimes a numbered findings
  list with distractor clues ("anti-virus definitions were up to date",
  "storage encryption was not effective").
- Blanks in the description (A, B; rarely 1 or 3), often inside a table cell
  (Table 1 Actions taken by Mr. T; Approaches and Specific Measures;
  Access Right Assignments; Evaluation Results) or inside a diagram label.
- Ends with a sentence pattern: `… caused by [A]. They proposed [B] …`,
  `To prevent similar issues …, [A]. Additionally, to quickly detect …, [B].`,
  `This time, the log entries must be [A] and then [B].`
- Instruction usually `select the most appropriate combination of answers`.
- Options: 6 (3×2) in 12 of 20; 9 (3×3) in 4. Options are short noun
  phrases or full sentences (up to ~20 words).
- Distractors: right category wrong threat (database encryption for SQLi,
  HTTPS for password guessing), prevention offered where detection is
  asked, impractical overreaction (abolish company telephones, prohibit
  SNS), option contradicting a stated clue or constraint (disabling a
  plugin when downtime ≤ 1 h/week), key ownership swaps
  (sender's/recipient's, public/private).
- One pure calculation (password entropy) and several that are
  mechanically decidable (log pattern classification, access matrix,
  SQL comment injection, zone permutations).

### Figures and tables, and a text form for each

| Element | Seen in | Text rendering |
|---|---|---|
| framed message (email, ransom note, incident summary, SQL template) | 2024A q17, 2024B q17, 2025A q17, 2026A q19 | box-drawing frame around preformatted lines |
| bullet / dash / numbered lists | most | plain list |
| tables with blanks in cells | 2024A q18, 2024B q17, 2026A q17–q19 | box table, blank cell shows `[ A ]` |
| log tables (Timestamp, Source IP, Username, Event, Result) | 2026A q17 | box table, monospace |
| formula | 2024B q18 | Unicode text `E = ⌊L × log₂(R)⌋` |
| network topology with zones | 2024A q20 | zone list (`PRIVATE: PC-1 … PC-n`), link list (`router — Internet (PUBLIC)`), optional ASCII sketch |
| sequence diagram | 2025A q18 | numbered messages `3. Server → Database: StoreFile([A](file, KDF(password)))` |
| architecture diagrams (boxes, arrows, `*` marker) | 2026A q20 | per figure: components as an indented tree, arrows as `A → B: label (HTTPS)`, marker as a suffix `(* token stored here)` |
