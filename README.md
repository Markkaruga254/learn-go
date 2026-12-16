# go-forge

Zero to working Go in 30 days: interview DSA, backend engineering and security tooling.

## Daily routine (about 4 hours)
1. 60 min: learn the day's topic and type every example yourself
2. 90 min: build task
3. 60 min: DSA problem. After 30 minutes stuck, read one hint, then re-solve it two days later
4. 30 min: notes, commit, push

No AI-written code in `days/` or `tools/`: you have to be able to write it in an interview.

## Start
Install Go from https://go.dev/dl, then `make day N=01`. Tests fail until you solve them.

Resources: https://go.dev/tour, https://gobyexample.com, https://go.dev/doc/effective_go

## Plan
| Day | Build | Solve |
|---|---|---|
| [1](days/day01) | hello CLI that prints your name from os.Args | FizzBuzz |
| [2](days/day02) | Caesar cipher encoder/decoder | Reverse String |
| [3](days/day03) | number stats: min, max, average of CLI args | Best Time to Buy and Sell Stock |
| [4](days/day04) | word frequency counter for a file | Two Sum |
| [5](days/day05) | inventory of hosts using a struct slice | Valid Anagram |
| [6](days/day06) | your own Stack type with Push and Pop | Valid Parentheses |
| [7](days/day07) | re-solve days 1-6 from a blank file | Binary Search |
| [8](days/day08) | add your own cases and a benchmark to days 1-7 | Contains Duplicate |
| [9](days/day09) | log parser: count failed logins per IP | Valid Palindrome |
| [10](days/day10) | file hasher (SHA-256) with flags | Longest Substring Without Repeats |
| [11](days/day11) | concurrent file hasher | Maximum Subarray |
| [12](days/day12) | worker pool with a bounded job queue | Product of Array Except Self |
| [13](days/day13) | cancel the worker pool on Ctrl-C | Merge Intervals |
| [14](days/day14) | TOOL 1a: echo server and client on localhost | Top K Frequent Elements (any order) |
| [15](days/day15) | TOOL 1b: concurrent TCP port scanner | Reverse Linked List |
| [16](days/day16) | TOOL 1c: banner grabbing and -json flag | Linked List Cycle |
| [17](days/day17) | TOOL 2: security header analyser | Maximum Depth of Binary Tree |
| [18](days/day18) | TOOL 3: directory enumerator with wordlist and rate limit | Level Order Traversal |
| [19](days/day19) | TOOL 4: subdomain resolver for a domain you own | Number of Islands |
| [20](days/day20) | run and read labs/target, then add logging middleware | Climbing Stairs |
| [21](days/day21) | TOOL 5: access-control differ against labs/target | House Robber |
| [22](days/day22) | CRUD API for scan results | Coin Change |
| [23](days/day23) | persist the API's data | Course Schedule |
| [24](days/day24) | fix your API: auth, ownership checks, then run your differ on it | Subsets |
| [25](days/day25) | containerise the API | Daily Temperatures |
| [26](days/day26) | extend CI to test your solved days | Search Rotated Sorted Array |
| [27](days/day27) | merge tools 1-3 into one CLI with subcommands | Kth Largest Element |
| [28](days/day28) | benchmark and speed up the scanner | Longest Increasing Subsequence |
| [29](days/day29) | write READMEs for every tool | Group Anagrams (any order) |
| [30](days/day30) | demo the toolkit and tag v1.0 | Merge K Sorted Lists |
