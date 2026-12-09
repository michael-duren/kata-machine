# 2D DP over two strings (`dp-2d-strings`)

## What it is for

Comparing two sequences: longest common subsequence, edit distance, interleaving, distinct subsequences. The state is
"how much of string a and how much of string b have I used", which is a 2D table `dp[i][j]` over prefixes.

## Spot it

- Two strings (or arrays) and a question about matching, aligning, or transforming one into the other.
- "Longest common subsequence / substring", "edit distance", "is s3 an interleaving of s1 and s2", "number of
  distinct subsequences".

## The idea

Let `dp[i][j]` = the answer for the prefixes `a[:i]` and `b[:j]`. Use a table of size `(n+1) × (m+1)` so that row 0
and column 0 represent empty prefixes, which removes edge cases.

**LCS** (a subsequence keeps order but may skip characters):
- If `a[i-1] == b[j-1]`, both last characters can be matched: `dp[i][j] = dp[i-1][j-1] + 1`.
- Otherwise drop one of them and take the better: `dp[i][j] = max(dp[i-1][j], dp[i][j-1])`.
Empty prefixes have LCS 0. The answer is `dp[n][m]`.

**Longest common substring** (contiguous) changes one thing: `dp[i][j]` = the length of the common run **ending
exactly** at `a[i-1]` and `b[j-1]`. On a match, `dp[i-1][j-1] + 1`; on a mismatch the run breaks, so 0. The answer is
the maximum over all cells, not the corner.

Edit distance is the same table with a min over insert/delete/replace; once LCS is automatic, the others are small
changes to the recurrence.

## Steps

LCS: `dp := make([][]int, n+1)`, each row `make([]int, m+1)`; for `i := 1..n`, `j := 1..m`: apply the recurrence;
return `dp[n][m]`.

Substring: same loops; on a match `dp[i][j] = dp[i-1][j-1] + 1` and `best = max(best, dp[i][j])`; otherwise 0. Return
`best`.

## Example

LCS of "abcde" and "ace": the table builds up to 3 ("ace").
Longest common substring of "abcdxyz" and "xyzabcd": runs "abcd" (4) and "xyz" (3); answer 4.

## Complexity

O(n × m) time and space. Space can drop to O(m) with two rows, since each row only reads the previous one.

## Pitfalls

- Indexing the strings with `i`/`j` instead of `i-1`/`j-1` in the (n+1)×(m+1) table.
- Substring: returning `dp[n][m]` instead of the max over all cells.
- Confusing subsequence (skips allowed) with substring (contiguous).

## In this drill

- `LCS(a, b)`: the length of the longest common subsequence of the byte strings `a` and `b`.
- `LongestCommonSubstring(a, b)`: the length of the longest contiguous run that appears in both.
