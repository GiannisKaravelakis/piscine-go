#!/bin/bash

# List files and directories, ignoring hidden ones and ./*
ls -p | grep -v '/\.' | 
# Sort by access time (newest first)
xargs stat -c '%X %n' | 
sort -rn | 
cut -d' ' -f2- |
# Join with commas and ensure dirs end with /
paste -sd ','