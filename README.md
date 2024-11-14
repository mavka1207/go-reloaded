# go-reloaded
Summary of Program Logic

Usage: <input.txt> <output.txt>

Main Execution:
Validates input arguments, reads the file, applies transformations, and writes the modified content to the output file.

File I/O Functions:
readFile and writeFile handle reading from and writing to specified files.

Transformation Pipeline:
The program follows a transformation pipeline:
Tokenization (createSlice): Separates text into individual words and punctuation marks.
Case Transformation (applyCaseTransformations): Converts cases or formats based on specific commands.
Replace 'a' with 'an' (replaceAWithAn): Adjusts 'a' to 'an' based on the next word's initial character.
Punctuation Correction (correctPunctuation): Fixes spaces around punctuation.
Quote Adjustment (correctQuotes): Removes unnecessary spaces within and around single quotes.
