#!/bin/sh
# A minimal scene program for the tests: a row of dots that blinks.
printf '\033[2J\033[H'
while :; do
	printf '\033[1;1H\033[38;2;90;120;80m. . . . .'
	sleep 0.5
	printf '\033[1;1H\033[38;2;60;80;50m . . . . '
	sleep 0.5
done
