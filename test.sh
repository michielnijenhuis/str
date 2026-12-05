#!/usr/bin/env bash

set -e

TEST_STRING="hello world"

function fail() {
    cli print --error "$1"
    exit 1
}

# bcrypt
if [ -z "$(str bcrypt "$TEST_STRING")" ]; then
    fail "Bcrypt conversion failed"
fi

# camel
if [ "$(str camel "$TEST_STRING")" != "helloWorld" ]; then
    fail "Camel case conversion failed"
fi

# capitalize
if [ "$(str capitalize "$TEST_STRING")" != "Hello world" ]; then
    fail "Capitalize conversion failed"
fi

# char at
if [ "$(str char-at "$TEST_STRING" 1)" != "e" ]; then
    fail "Char at conversion failed. Expected char 'e' at index 1, got '$(str char-at "$TEST_STRING" 1)'"
fi

# contains
if ! str contains "$TEST_STRING" "hello"; then
    fail "Contains check failed"
fi

# ends with
if ! str ends-with "$TEST_STRING" "world"; then
    fail "Ends with check failed"
fi

# from base64
if [ "$(str from-base64 "aGVsbG8gd29ybGQ=")" != "$TEST_STRING" ]; then
    fail "Base64 conversion failed"
fi

# is-uuid
if ! str is-uuid "550e8400-e29b-41d4-a716-446655440000"; then
    fail "UUID check failed"
fi

# join
if [ "$(str join --glue "," "hello" "world")" != "hello,world" ]; then
    fail "Join conversion failed"
fi

# json
if [ "$(str json "\"$TEST_STRING\"")" != "\"$TEST_STRING\"" ]; then
    fail "JSON conversion failed"
fi

# kebab
if [ "$(str kebab "$TEST_STRING")" != "hello-world" ]; then
    fail "Kebab case conversion failed"
fi

# len
if [ "$(str len "$TEST_STRING")" -ne 11 ]; then
    fail "Length is not 11"
fi

# lower
if [ "$(str lower "HeLLO WORLD")" != "$TEST_STRING" ]; then
    fail "Lower case conversion failed"
fi

# numbers
if [ "$(str numbers "abc123")" -ne 123 ]; then
    fail "Numbers extraction failed"
fi

# pad end
if [ "$(str pad-end "$TEST_STRING" 15 --fill="-")" != "hello world----" ]; then
    fail "Pad end conversion failed"
fi

# pad start
if [ "$(str pad-start "$TEST_STRING" 15 --fill="-")" != "----hello world" ]; then
    fail "Pad start conversion failed"
fi

# pascal
if [ "$(str pascal "$TEST_STRING")" != "HelloWorld" ]; then
    fail "Pascal case conversion failed"
fi

# password
if [ -z "$(str password)" ]; then
    fail "Password generation failed"
fi

# random
if [ -z "$(str random)" ]; then
    fail "Random generation failed"
fi

# repeat
if [ "$(str repeat "$TEST_STRING" 3)" != "$TEST_STRING$TEST_STRING$TEST_STRING" ]; then
    fail "Repeat conversion failed"
fi

# replace
if [ "$(str replace "$TEST_STRING" "world" "universe")" != "hello universe" ]; then
    fail "Replace conversion failed"
fi

# reverse
if [ "$(str reverse "$TEST_STRING")" != "dlrow olleh" ]; then
    fail "Reverse conversion failed"
fi

# slice
if [ "$(str slice "$TEST_STRING" 0 5)" != "hello" ]; then
    fail "Slice conversion failed"
fi

# snake
if [ "$(str snake "$TEST_STRING")" != "hello_world" ]; then
    fail "Snake case conversion failed"
fi

# squish
if [ "$(str squish "  hello   world  ")" != "$TEST_STRING" ]; then
    fail "Squish conversion failed"
fi

# starts with
if ! str starts-with "$TEST_STRING" "hello"; then
    fail "Starts with check failed"
fi

# substr count
if [ "$(str substr-count "$TEST_STRING" "l")" -ne 3 ]; then
    fail "Substring count failed"
fi

cli print --success "All tests passed"
