// Package pseudo interprets the pseudocode notation of the ITPEC FE
// Subject B exam (the English version of IPA's 科目B 擬似言語), so exam
// programs can be run, checked against expected answers, and traced line
// by line.
//
// Usage:
//
//	prog, err := pseudo.Parse(src)
//	in := pseudo.New(prog, pseudo.Options{Output: os.Stdout})
//	v, err := in.Call("binarySearch", []int{1, 2, 3}, 2, 1, 3)
//	v, err = in.Eval("binarySearch({1, 2, 3}, 2, 1, 3)")
//
// # Notation
//
// Declarations, inside functions or at top level ("global:" is optional):
//
//	integer: x ← 5, y        real, character, string, boolean, bit8 (also 8-bit), class names
//	integer array: a         also "integer []: a"; 2D: "integer [][]", "integer [,]", "integer array array"
//	global: integer: n ← 1   a declaration may continue on the next line starting with ←
//
// Statements:
//
//	x ← expr                 (also <-)
//	if (c) … elseif (c) … else … endif
//	while (c) … endwhile
//	do … while (c)           the closing while sits at the indentation of do
//	for (increase i from 1 to n by 1) … endfor     also "i increases from", "decrease"/"decreases"; "by" defaults to 1
//	for (each x in a) … endfor
//	exit the while block     any "exit …" line, or break, leaves the innermost loop; continue
//	exit the for block marked α    leaves the loop whose first line ends with the comment "// α"
//	return [expr]
//	output a, b              one line; items joined by a space unless one of the pair is a string
//	output a and ", "        same as a comma; so a boolean and/or in output needs parentheses
//	append x to [the end of] a     also "add x to the end of a", "append the value of x at the end of a",
//	                         "add the return value of f(…) to the end of a"; a may be a string variable
//	prepend x to a           adds x at the start of an array or string variable
//	swap a and b             also "swap the values of a[i] and a[i + 1]"
//	f(args), obj.method(args)
//
// Functions and procedures start with ○ (〇 ◯, or an ASCII "o"/"O" followed
// by a word):
//
//	○integer: f(integer: n, integer array: a)
//	○proc(string: s)
//
// A body ends at the next ○ definition, class, global declaration, or the
// first line indented no deeper than its ○. Other top-level lines are a
// script run in order by Interp.Run.
//
// Classes, which exams describe in tables, are declared as:
//
//	class ListElement
//	  integer: val
//	  ListElement: next ← undefined
//	  ○ListElement(integer: v)      constructor: a method named like the class
//	    val ← v
//	  ○integer: get()
//	    return val                 member variables by bare name, or this.val
//	endclass
//
// Without a constructor, ListElement(1, other) assigns the arguments to the
// member variables in declaration order (missing ones stay undefined).
//
// Exams describe a subclass in prose ("The class Cuboid is a subclass of
// the class Rectangle"); it is declared with extends. A subclass inherits
// member variables and methods and may override methods; super(…) runs
// the superclass constructor and super.m(…) the superclass method:
//
//	class Cuboid extends Rectangle
//	  integer: height
//	  ○Cuboid(integer: l, integer: w, integer: h)
//	    super(l, w)
//	    height ← h
//	  ○output()                     any word may name a method
//	    output "(", length, ", ", width, ", ", height, ")"
//	endclass
//
// Methods are chosen by the object's class at run time. Without a
// constructor, positional arguments fill the superclass member variables
// first.
//
// Expressions: integer, real, "string" ('…' and “…” too), true, false,
// undefined, {1, 2, 3}, {{1}, {2}}, {}, {elements comprising 1000 {undefined}},
// {n zeros}, {100 undefined},
// a[i], m[i][j], m[i, j], obj.field, f(…), obj.m(…), and the phrases
//
//	[the] number of elements in a     [the] number of characters in s
//	[the] length of s                 [the] integer part of x
//	the i-th character of string s    the k-th element of a
//	x is undefined, x is not undefined, x is [not] equal to y
//	x exists in a                     element of an array, or substring of a string
//	[the] square root of x            [the] absolute value of x
//	x raised to the power of y        x squared, x², 10⁻⁷, xᵏ
//	π, ∞ (-∞ may initialize an integer variable as a running maximum)
//
// Built-in functions, which exams describe in a table or a sentence (a
// function the program defines with the same name takes precedence):
//
//	pow(x, y)      real x raised to the power of y
//	sqrt(x)        real square root
//	abs(x)         absolute value, integer for an integer
//	floor(x)       integer, the closest integer ≤ x
//	log(x)         real natural logarithm
//	max(…), min(…) of numbers or of one array of numbers
//	split(s)       string array, the words of s separated by spaces
//	length(x)      number of characters of a string or elements of an array
//	getChar(s, i)  character at position i of s
//	findSubstring(s, sub, start)  position of the first sub in s at or
//	               after start; 0 (with 0-based arrays, -1) if none
//	random_int(lo, hi)  random integer from lo to hi; Options.Seed makes
//	               runs reproducible
//
// Powers written with superscripts or words are integer when both
// operands are integers and the exponent isn't negative, real otherwise.
//
// Operator precedence, highest first (as in the IPA notation table; the
// bitwise operators, which exams define per question, sit where Python
// puts them):
//
//	not, unary + -
//	× ÷ mod          (* / also accepted)
//	+ -
//	<< >>            bitwise shifts (>> is a logical shift)
//	&                bitwise AND
//	^                bitwise XOR
//	|                bitwise OR
//	= ≠ < ≤ > ≥      (!= <> <= >= also accepted; not chained)
//	and
//	or
//
// # Semantics
//
//   - Arrays are 1-based; with Options.ZeroBased, for questions stating
//     "the array index starts at 0", 0-based. Indexing outside the array
//     is a runtime error reporting the index and the length. Strings index
//     like arrays of characters but can't be assigned to element-wise.
//     "the i-th element" counts from 1 either way.
//   - Arrays and objects are references: assigning or passing one shares
//     it. Integers, reals, strings and booleans are copied.
//   - ÷ (or /) on two integers is integer division truncated toward zero;
//     with a real operand it is real division. Options.RealDivision makes
//     it real division for integers too, for questions stating "division
//     is performed in data type real" (in the stem or in a comment).
//     mod takes the dividend's sign.
//   - A real stored in an integer variable must be whole; use
//     "integer part of". An integer stored in a real variable becomes real.
//   - An integer literal of exactly 8 binary digits, such as 00001100, is
//     binary (exams write 8-bit values that way), so the decimal numbers
//     10000000 or 11111111 can't be written as literals. A bit8 variable
//     keeps the low 8 bits of what is stored in it.
//   - and/or evaluate their right side only when needed.
//   - = and ≠ compare numbers by value and arrays/objects by identity;
//     anything equals undefined only if it is undefined. Arithmetic or
//     ordering with undefined is an error.
//   - A for loop's bound and step are re-evaluated before each check (like
//     the equivalent while loop); afterwards the variable holds the first
//     value that failed the check.
//   - Variables declared without a value are undefined. Assigning an
//     undeclared name creates it in the current scope; reading one is an
//     error. Names resolve to locals, then the current object's member
//     variables, then globals.
//   - Execution stops with an error after Options.MaxSteps statements or
//     Options.MaxDepth nested calls.
//
// # Not supported
//
// Notation seen in real new-format questions that is left out on purpose;
// transcriptions in testdata rewrite it:
//
//   - Prose initializers such as {alphanumeric characters, ".", "_", "-"}
//     (2026A Q13) or "the root node of BST on the left side of the figure"
//     (2025B Q13): they refer to text or figures outside the program, so
//     each is a one-off; write the value out.
//   - Hexadecimal numbers such as 7FF(16) (2026A Q16): they appear only in
//     the stem, never in a program.
//   - Exam typos such as "=" for "←" or a declaration without its colon
//     ("integer M", "integer val"). Accepting them would hide mistakes in
//     generated programs; transcriptions fix them.
package pseudo
