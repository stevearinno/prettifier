# Itinerary Prettifier

A command line tool which can prettify flight itinerarie. This tool reads a text-based itinerary from an input file and converts dates, times, and airport codes from a concise format into a human-readable one. It generates output text file of the converted format and displays them on the terminal.

## Table of contents
- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [Project structure](#project-structure)
- [Bonus features](#bonus-features)

## Features

- **Airport Code Conversion:** Converts both IATA and ICAO codes into either full airport names or city names.

- **Airport Names:** IATA and ICAO codes which are preceeded with ``#`` and ``##`` respectively are converted into a full airport names.

- **City Names:** A ``*`` prefix is used to generate city names where the airport is located.

- **Date & Time Formatting:** Converts ISO 8601 timestamps into human-readable formats.

- **Whitespace Normalization:** Replaces vertical tabs, form feeds, and carriage returns with standard newlines. Multiple blank lines is replaced with only a blank line.

- **Error Handling:** Validates CSV file containing airport information.


## Installation

Through Gitea:
```bash
git clone https://gitea.kood.tech/stefanuswirdatmadja/prettifier.git
cd prettifier
go build -o prettifier .
```

Through Github:
```bash
git clone https://github.com/stevearinno/prettifier.git
cd prettifier
go build -o prettifier
```

## Usage

Ensure you have Go installed (version 1.25 or higher is recommended).

```bash
go run . ./input.txt ./output.txt ./airport-lookup.csv
```

### Flags

-``-h``: Displays the usage information

```bash
# Standard run
go run . ./input.txt ./output.txt ./airport-lookup.csv
```

## Project structure

```
.
├── go.mod
├── main.go                  # Main file, reads input arguments, arguments passing
├── prettifier.go            # Arguments checking and input validator
├── converter/
│   ├── datetime.go          # Date and Time parsing and formatting
│   ├── location.go          # Airport code conversion and formatting
│   ├── lookup.go            # CSV input file conversion into lookup map
│   └── newline.go           # Normalizes vertical whitespaces and blank lines
├── handler/
│   ├── file.go              # Input file reader and output file writer
│   ├── message.go           # Help and error messages display
│   ├── progress.go          # Progress bar process display
└── tests/
    ├── datetime_test.go     # Unit tests for date/time logic
    ├── file_test.go         # Unit tests for input reader and output writer
    ├── location_test.go     # Unit tests for airport code conversion
    ├── lookup_test.go       # Unit tests for CSV conversion logic
    ├── message_test.go      # Unit tests for help and error messages
    ├── newline_test.go      # Unit tests for whitespace normalization
    └── progress_test.go     # Unit tests for progress bar display
```

## Bonus features

1. **Dynamic Airport Lookup Column Order:** This feature enables dynamic ordering of the CSV column without ruining the output generation.

2. **Colored Output Format:** The output is diplayed in the terminal window with additional color format to highlight the important information. However, the format is not shown on the generated output text file.

3. **City Name Support:** Adding the ``*`` prefix generates the municipality/city name.

4. **Progress Bar:** The airplane animation is used for showing the progress to the user. When the error happens, the animation of crash icon is displayed with the error text.


## Credits

Stefanus Wirdatmadja - ``k-swirdat``

Gitea: [stefanuswirdatmadja](https://gitea.kood.tech/stefanuswirdatmadja)

Github: [stevearinno](https://github.com/stevearinno)
