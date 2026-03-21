# Project: Election Results Viewer

## Acceptance Criteria
- Application is to be a web application
- On root index user is to be presented with a map of Cook county and Chicago
- There should be a drop down for each primary race. A user can select one race at a time
- User will see map with precinct level shapes color coded demonstrating votes received per each candidate

## Context
This project is concerned with displaying results for the 2026 Cook county primary in
Illinois. Election results from the Chicago and Suburban Cook County should be merged together and stored
in a database. The database should also contain shape files for the wards and precincts within the City of Chicago and suburban Cook county.

## Data Sources
2026 Primary results for Chicago can be found at https://chicagoelections.gov/elections/results/76
2026 Primary results for Cook County suburban can be found at https://results326.cookcountyclerkil.gov/
Chicago Ward Precinct shapes can be found at https://data.cityofchicago.org/Facilities-Geographic-Boundaries/Boundaries-Ward-Precincts-2022-Map/wg6q-fzh8
Suburban Cook county election precincts can be found at https://datacatalog.cookcountyil.gov/Boundaries-Districts/Suburban-Cook-Election-Precincts-Current/k7sw-w3b8/about_data

## Stack
- DuckDB
- Golang
- Typescript
