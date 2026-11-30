# LeetCode commands

This folder uses [`leetgo`](https://github.com/j178/leetgo) (v1.5.2) to fetch, test and submit LeetCode problems in Go.
Run every command from inside this folder.

## Everyday flow

```shell
leetgo pick two-sum        # 1. fetch a problem
# 2. write your solution in go/<number>.<name>/solution.go,
#    between the "@lc code=begin" and "@lc code=end" markers
leetgo test last -L        # 3. run the sample cases on your machine
leetgo submit last         # 4. submit to LeetCode
```

Steps 3 and 4 in one go: `leetgo test last -L -s` (submits only if every local case passes).

## Naming a problem

Most commands take a problem identifier. Any of these work:

| Identifier | Means |
| --- | --- |
| `1` | problem number |
| `two-sum` | problem name as it appears in the URL |
| `today` | today's daily question |
| `yesterday`, `today-2`, `today-3` | earlier daily questions |
| `last` | the problem you fetched most recently |

## Fetch

| Command | What it does |
| --- | --- |
| `leetgo pick` | Opens a searchable list; filter by difficulty, status and tags (press `?` for shortcuts) |
| `leetgo pick 1` | Fetch by number |
| `leetgo pick two-sum` | Fetch by name |
| `leetgo pick today` | Fetch today's daily question |
| `leetgo pick 1 --skip-editor` | Fetch without opening VS Code |

Each fetch creates a folder such as `go/0001.two-sum/` containing:

- `solution.go`: the starter code, where you write your answer
- `question.md`: the problem statement
- `testcases.txt`: the sample inputs and expected outputs

## Look without fetching

| Command | What it does |
| --- | --- |
| `leetgo info 1` | Show a summary of the problem in the terminal |
| `leetgo info 1 --full` | Show the full problem details |
| `leetgo open 1` | Open the problem page in your browser |
| `leetgo edit last` | Open the solution file in VS Code |

## Test

| Command | What it does |
| --- | --- |
| `leetgo test last -L` | Run the cases in `testcases.txt` on your machine |
| `leetgo test last` | Run them on LeetCode's servers (not counted as a submission) |
| `leetgo test last -B` | Run both locally and on LeetCode's servers |
| `leetgo test last -L -t 2` | Run only case 2 (`1-3`, `-1` and `2-` also work) |
| `leetgo test last -L -s` | Test locally, then submit if everything passes |
| `leetgo test last -L -s -f` | Submit even if a local case fails |

To add your own test case, append it to `testcases.txt`:

```
input:
[3,3]
6
output:
[0,1]
```

If you leave `output:` blank and run `leetgo test last` (without `-L`), LeetCode's servers fill in the expected answer.

## Submit

| Command | What it does |
| --- | --- |
| `leetgo submit last` | Submit the most recently fetched problem |
| `leetgo submit 1` | Submit by number |
| `leetgo submit two-sum` | Submit by name |

## Contests

| Command | What it does |
| --- | --- |
| `leetgo contest` | Pick a contest and generate its problems |
| `leetgo contest w330` | Generate weekly contest 330 (`b100` for biweekly 100) |
| `leetgo test w330/1 -L` | Test the first problem of that contest |
| `leetgo submit w330/` | Submit every problem of that contest (keep the trailing slash) |

## Housekeeping

| Command | What it does |
| --- | --- |
| `leetgo cache update` | Refresh the local list of problems (run when a new problem isn't found) |
| `leetgo --help` | List all commands |
| `leetgo <command> --help` | Show the options for one command |

Short forms: `p` for `pick`, `t` for `test`, `s` for `submit`, `i` for `info`, `e` for `edit`, `c` for `contest`.

## When login stops working

The login comes from three browser cookies stored in `.env` (never committed). They expire from time to time. To refresh them:

1. Open leetcode.com in your browser while logged in.
2. Open DevTools → Application → Cookies → `https://leetcode.com`.
3. Copy the new values into `.env`:
   - `LEETCODE_SESSION` ← the `LEETCODE_SESSION` cookie
   - `LEETCODE_CSRFTOKEN` ← the `csrftoken` cookie
   - `LEETCODE_CFCLEARANCE` ← the `cf_clearance` cookie

Settings such as language, folder layout and editor live in `leetgo.yaml`.
