package pseudo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExamPrograms runs programs from testdata. The 20xx files are real
// Subject B questions with the correct answer filled into the blanks; the
// expected results are the ones the official answer implies.
func TestExamPrograms(t *testing.T) {
	const corpus = `{"ITPEC includes members from 6 countries", "many students prepare for the exam", "The ITPEC exam is essential for IT professionals"}`
	tests := []struct {
		file  string
		calls []string // evaluated in order after the top level ran
		out   string   // expected output of the whole run
		want  any      // expected value of the last call, via ToGo
	}{
		{"2024a_q01_grade.pseudo", []string{"{grade(100), grade(80), grade(79), grade(50), grade(49), grade(0)}"}, "",
			[]any{"D", "D", "P", "P", "F", "F"}},
		{"2024a_q08_stack.pseudo",
			[]string{"{push(1), push(2), push(3), push(4), push(5), pop(), pop(), pop(), pop(), pop(), empty()}"}, "",
			[]any{true, true, true, true, false, int64(4), int64(3), int64(2), int64(1), int64(-1), true}},
		{"2024a_q10_circular_list.pseudo", []string{"Insert(1)", "Insert(2)", "Insert(3)", "values()"}, "",
			[]any{int64(1), int64(2), int64(3)}},
		{"2024a_q11_selection_sort.pseudo", nil, "{5, 6, 11, 12, 13}\n", nil},
		{"2024a_q12_palindrome.pseudo",
			[]string{`isPalindrome("MADAM")`, `isPalindrome("ABBA")`, `isPalindrome("ABCA")`, `isPalindrome("A")`},
			"MADAM is a palindrome.\nABBA is a palindrome.\nABCA is not a palindrome.\nA is a palindrome.\n", nil},
		{"2025a_q07_binary_search.pseudo", []string{"binarySearch({1, 2, 3, 4, 5, 6}, 5, 1, 6)"}, "call\n", int64(5)},
		{"2025a_q07_binary_search.pseudo", []string{"binarySearch({1, 2, 3, 4, 5, 6}, 7, 1, 6)"}, "call\ncall\ncall\n", int64(-1)},
		{"2025a_q09_same_tree.pseudo", []string{
			"{isSameTree(TreeNode(1, TreeNode(2), TreeNode(3)), TreeNode(1, TreeNode(2), TreeNode(3))), " +
				"isSameTree(TreeNode(1, TreeNode(2)), TreeNode(1, undefined, TreeNode(2))), " +
				"isSameTree(undefined, undefined), " +
				"isSameTree(TreeNode(1), TreeNode(2))}"}, "",
			[]any{true, false, true, false}},
		{"2025a_q13_max_subarray.pseudo", []string{"maximumSubarray({-2, 1, -3, 4, -1, 2, 1, -5, 4})"}, "6 4 7\n", nil},
		{"2024b_q09_dfs.pseudo", []string{"traverse(1)"}, "1\n2\n3\n5\n4\n", nil},
		{"2024b_q13_hash.pseudo", []string{"insertData(5, 50)", "insertData(1005, 51)", "insertData(999, 52)", "insertData(1999, 53)",
			"{hashTable[6], hashTable[7], hashTable[1000], hashTable[1], hashTable[2]}"}, "",
			[]any{[]any{int64(5), int64(50)}, []any{int64(1005), int64(51)}, []any{int64(999), int64(52)}, []any{int64(1999), int64(53)}, []any{nil}}},
		{"2025b_q09_bfs.pseudo", []string{"traverse(1)"}, "1\n2\n4\n3\n5\n", nil},
		{"2024b_q08_prio_queue.pseudo", []string{"prioSched()"}, "J\nM\nF\nK\nE\nL\n", nil},
		{"2024a_q14_cosine_similarity.pseudo", []string{"calcSim({2, 2, 1, 0, 4}, {3, 1, 1, 1, 2})"}, "", 0.85},
		{"2024a_q16_sin_maclaurin.pseudo", []string{"{abs(m_sin(1.0) - 0.841471) < 0.000001, abs(m_sin(-2.5) - (-0.598472)) < 0.000001}"}, "",
			[]any{true, true}},
		{"2024b_q03_second_largest.pseudo", nil, "7\n", nil},
		{"2024b_q06_quadratic_roots.pseudo", []string{"findRoots(1, -5, 6)", "findRoots(1, 2, 1)"}, "root1 = 3.0 and root2 = 2.0\nroot1 = root2 = -1.0\n", nil},
		{"2025a_q05_pow.pseudo", []string{"calc(4, 9)"}, "", 25.0},
		{"2025a_q14_cos_maclaurin.pseudo", []string{"{abs(cosine(60) - 0.5) < 0.000001, abs(cosine(180) + 1) < 0.000001}"}, "", []any{true, true}},
		{"2025b_q05_primes.pseudo", []string{"printPrime(6)"}, " 2\n 3\n 5\n 7\n 11\n 13\n", nil},
		{"2026a_q06_complex_roots.pseudo", []string{"quadEquation(1, -2, 1)", "quadEquation(1, -5, 6)", "quadEquation(1, -2, 5)"},
			"root1=root2=1.0\nroot1=3.0\nroot2=2.0\nroot1=1.0+2.0i\nroot2=1.0-2.0i\n", nil},
		{"2024b_q05_geometric_mean.pseudo", []string{"abs(calcGeoMean({1, 2, 4}) - 2) < 0.000001"}, "", true},
		{"2025a_q15_minkowski.pseudo", []string{"{calcDistance({3, 1, 5, 2}, {4, 6, 2, 3}, 1), calcDistance({3, 1, 5, 2}, {4, 6, 2, 3}, 2)}"}, "",
			[]any{10.0, 6.0}},
		{"2026a_q14_percentile.pseudo", []string{"calculatePercentile({30, 60, 80, 72, 15})"}, "",
			[]any{25.0, 50.0, 100.0, 75.0, 0.0}},
		{"2024b_q11_insertion_sort.pseudo", []string{"sort({5, 2, 9, 1, 5, 6})", "sort({2, 1})"}, "{1, 2, 5, 5, 6, 9}\n{1, 2}\n", nil},
		{"2025b_q11_bubble_sort.pseudo", []string{"quickBubble({18, 1, 8, 6, 2, 9, 12, 14, 7, 11})"}, "",
			[]any{int64(1), int64(2), int64(6), int64(7), int64(8), int64(9), int64(11), int64(12), int64(14), int64(18)}},
		{"2024a_q15_ngrams.pseudo", []string{`NGRAMS(2, "ITPEC includes members from 6 countries")`, `NGRAMS(3, "a b c")`},
			"ITPEC includes \nincludes members \nmembers from \nfrom 6 \n6 countries \na b c \n", nil},
		{"2025b_q03_subarray_sum.pseudo", []string{"subArraySum({6, 3, 2, 5, 1, 1, 7, 3}, 14)", "subArraySum({6, 3}, 4)"},
			"4 7\nNo subarray found\n", nil},
		{"2025b_q15_idf.pseudo", []string{`{calcIDF("ITPEC", ` + corpus + `), abs(calcIDF("many", ` + corpus + `) - 0.405465) < 0.000001}`}, "",
			[]any{0.0, true}},
		{"2025a_q08_reverse_stack.pseudo", []string{`{reverse("ITPEC"), reverse("A"), reverse("")}`}, "", []any{"CEPTI", "A", ""}},
		{"2026a_q11_counting_sort.pseudo", []string{"countSort({3, 6, 1, 5, 3, 4, 5}, 6)"}, "",
			[]any{int64(1), int64(3), int64(3), int64(4), int64(5), int64(5), int64(6)}},
		{"2024b_q14_quantiles.pseudo", []string{"summarize({0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1})"}, "",
			[]any{0.1, 0.3, 0.5, 0.7, 1.0}},
		{"2026a_q13_extract_emails.pseudo", []string{
			`{extractEmails("Contact us at john.doe@example.com or jane_smith@test.org for support."), extractEmails("a@b@c"), extractEmails("@x y@")}`}, "",
			[]any{[]any{"john.doe@example.com", "jane_smith@test.org"}, []any{"a@b", "b@c"}, []any{}}},
		{"2025a_q11_counting_sort.pseudo", []string{"sort({9, 3, 2, 0, 9, 3, 0, 1, 5, 3, 8})"},
			"0, \n0, \n1, \n2, \n3, \n3, \n3, \n5, \n8, \n9, \n9, \n", nil},
		// the queue state of the stem's figure, then enqueue(51) and dequeue()
		{"2026a_q08_circular_queue.pseudo", []string{
			"{enqueue(34), enqueue(1), enqueue(2), enqueue(17), dequeue(), dequeue(), dequeue(), enqueue(13), enqueue(27), enqueue(19), enqueue(34)}",
			"{count, front, rear, enqueue(51), dequeue(), item}"}, "",
			[]any{int64(5), int64(3), int64(1), true, int64(17),
				[]any{int64(34), int64(51), nil, nil, int64(13), int64(27), int64(19)}}},
		{"2025b_q16_jaccard.pseudo", []string{"{jaccardSimilarity({3, 4, 6, 7}, {2, 4, 5}), jaccardSimilarity({1, 2}, {1, 2})}"}, "",
			[]any{1.0 / 6, 1.0}},
		{"2024a_q06_count_bits.pseudo", []string{"{count1(11001011), count1(00000000), count1(11111111)}"}, "",
			[]any{int64(5), int64(0), int64(8)}},
		{"2025a_q06_gray_code.pseudo", []string{"{GrayBiCon(00001100) = 00001000, GrayBiCon(00000001), GrayBiCon(10000000)}"}, "",
			[]any{true, int64(1), int64(255)}},
		{"2025b_q06_inheritance.pseudo", []string{"f2.enlarge(f2)", "f2.output()"}, "(14, 6)\n(18, 8, 14)\n", nil},
		// Monte Carlo with the default seed; the estimate is near 244/495
		{"2025a_q16_craps.pseudo", []string{"{wins_sum + lose_sum, abs(result - pt) < 0.02}"}, "0.4914 0.0031024590163934557\n",
			[]any{int64(10000), true}},
		{"algorithms.pseudo", []string{"{sorted({5, 2, 9, 1, 5, 6}, false), sorted({5, 2, 9, 1, 5, 6}, true), sorted({}, true), sorted({1}, false)}"}, "",
			[]any{
				[]any{int64(1), int64(2), int64(5), int64(5), int64(6), int64(9)},
				[]any{int64(1), int64(2), int64(5), int64(5), int64(6), int64(9)},
				[]any{}, []any{int64(1)},
			}},
		{"algorithms.pseudo", []string{"{fib(1), fib(2), fib(10), gcd(48, 18), gcd(7, 13)}"}, "",
			[]any{int64(1), int64(1), int64(55), int64(6), int64(1)}},
		{"algorithms.pseudo", []string{"multiply({{1, 2}, {3, 4}}, {{5, 6}, {7, 8}})"}, "",
			[]any{[]any{int64(19), int64(22)}, []any{int64(43), int64(50)}}},
		{"algorithms.pseudo", []string{`{reverse("ITPEC"), countVowels("EDUCATION"), reverse("")}`}, "",
			[]any{"CEPTI", int64(5), ""}},
		{"algorithms.pseudo", []string{"primes(30)"}, "",
			[]any{int64(2), int64(3), int64(5), int64(7), int64(11), int64(13), int64(17), int64(19), int64(23), int64(29)}},
	}
	// conditions the question stems state
	stem := map[string]Options{
		"2024b_q05_geometric_mean.pseudo": {RealDivision: true},
		"2025a_q15_minkowski.pseudo":      {RealDivision: true},
		"2026a_q14_percentile.pseudo":     {RealDivision: true},
		"2025b_q15_idf.pseudo":            {RealDivision: true},
		"2025a_q11_counting_sort.pseudo":  {ZeroBased: true},
		"2026a_q08_circular_queue.pseudo": {ZeroBased: true},
		"2025b_q16_jaccard.pseudo":        {ZeroBased: true, RealDivision: true},
		"2025a_q16_craps.pseudo":          {RealDivision: true},
	}
	for _, tt := range tests {
		t.Run(tt.file+" "+strings.Join(tt.calls, "; "), func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("testdata", tt.file))
			require.NoError(t, err)
			prog, err := Parse(string(src))
			require.NoError(t, err)
			var out strings.Builder
			opts := stem[tt.file]
			opts.Output = &out
			in := New(prog, opts)
			require.NoError(t, in.Run())
			var v Value
			for _, c := range tt.calls {
				v, err = in.Eval(c)
				require.NoError(t, err, c)
			}
			assert.Equal(t, tt.out, out.String())
			assert.Equal(t, tt.want, ToGo(v))
		})
	}
}

// TestExamWrongAnswers checks that plugging a wrong option into a blank
// changes the result, so running a program can tell answer options apart.
func TestExamWrongAnswers(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "2024a_q11_selection_sort.pseudo"))
	require.NoError(t, err)
	tests := []struct {
		option, old, new string
		out              string
	}{
		{"a: A = 1", "from i + 1 to", "from 1 to", "{11, 13, 12, 5, 6}\n"},
		{"g: B = >", "data[j] < data[minPos]", "data[j] > data[minPos]", "{13, 12, 11, 6, 5}\n"},
		{"f: C = data[i + 1]", "temp ← data[i]\n  data[i] ←", "temp ← data[i + 1]\n  data[i + 1] ←", "{12, 13, 11, 6, 5}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.option, func(t *testing.T) {
			changed := strings.Replace(string(src), tt.old, tt.new, 1)
			require.NotEqual(t, string(src), changed)
			out, _, err := run(t, changed, "")
			require.NoError(t, err)
			assert.Equal(t, tt.out, out)
		})
	}
}
