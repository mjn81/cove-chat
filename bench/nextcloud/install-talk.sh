#!/bin/sh
# Runs once after Nextcloud's first installation (official image hook).
php /var/www/html/occ app:install spreed
# Load tests create many users and log them in from one address.
php /var/www/html/occ config:system:set ratelimit.protection.enabled --value=false --type=boolean
php /var/www/html/occ config:system:set auth.bruteforce.protection.enabled --value=false --type=boolean
