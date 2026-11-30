# 0095 Explore map: numbers of 0093

Goal: what `tasks/0093-explore.md` says was measured is what was measured.

Paths: `tasks/0093-explore.md`, `tasks/0095-explore-numbers.md`.

Acceptance:
- The benchmark's board has 115 steps, not 117, which is the number of the
  other board of 1000 posts.
- The broken rules are 199, of which the tests notice 195: two of them were
  never tried when 0093 was written, as their patterns matched nothing.

Changed tests: none.

Checked by hand: the benchmark's steps counted in a copy of 053e616, and the
two rules broken there one at a time. The tests fail for both.

Follow-ups: none.
