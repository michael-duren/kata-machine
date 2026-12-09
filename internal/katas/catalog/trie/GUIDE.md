# Trie / prefix tree (`trie`)

## What it is for

Storing a set of words so you can check whole words **and prefixes** in time proportional to the word length,
independent of how many words are stored. Each node represents a prefix; following one child per letter spells a
word.

## Spot it

- "Implement Trie": insert / search / startsWith.
- "Search words with wildcards" (Design Add and Search Words: `.` matches any letter, so DFS over all children).
- "Word Search II": find many dictionary words in a grid at once (DFS the grid while walking the trie, pruning when no
  word has the current prefix).
- Autocomplete, "count words with this prefix", longest common prefix.

## The idea

A node has up to 26 children (one per lowercase letter) and a flag saying "a word ends here". A fixed array
`children [26]*node` indexed by `c - 'a'` is simplest and fast; a map works for bigger alphabets.

- **Insert**: start at the root; for each letter, create the child if it is missing, then move to it. Mark the last
  node as a word end.
- **Walk** (shared helper): follow the letters; return the node you end on, or nil if some child is missing.
- **Search(word)**: walk, then check the end flag (a prefix of a stored word is not a stored word).
- **StartsWith(prefix)**: walk succeeds (non-nil).
- **CountPrefix(prefix)**: keep a counter on every node of how many inserted words pass through it; increment along
  the path on each insert (including repeats). Walk to the prefix's node and return its counter.

## Steps

1. `type node struct { children [26]*node; end bool; pass int }`; `Trie` holds a root node.
2. Insert: `cur := root`; for each byte `c`: `i := c - 'a'`; if `cur.children[i] == nil` create it; move;
   `cur.pass++`. Then `cur.end = true`.
3. walk(s): `cur := root`; for each byte: `cur = cur.children[c-'a']`; if nil return nil. Return `cur`.
4. Search: `n := walk(word); return n != nil && n.end`. StartsWith: `walk(prefix) != nil`. CountPrefix: walk, then
   `pass` (or 0 for nil).

## Example

Insert "apple", "app". Search("app") is true (the end flag is set at the second 'p'). Search("ap") is false.
StartsWith("ap") is true. CountPrefix("app") = 2, CountPrefix("appl") = 1.

## Complexity

O(L) per operation for a word of length L. Space O(total letters × 26) pointers in the worst case.

## Pitfalls

- Search returning true for a prefix: check the end flag.
- Forgetting to mark the end node.
- CountPrefix of the empty prefix: the root is not incremented on insert, so either count it there too or handle ""
  separately (the tests expect the number of inserted words).
- Your stub keeps `Trie` empty: you design the node type and fields yourself.

## In this drill

- `Trie`: the struct; you design its fields.
- `New()`: an empty trie.
- `Insert(word)`: add a lowercase word (repeats allowed).
- `Search(word)`: whether exactly this word was inserted.
- `StartsWith(prefix)`: whether any inserted word begins with `prefix`.
- `CountPrefix(prefix)`: how many inserted words (counting repeats) begin with `prefix`.
