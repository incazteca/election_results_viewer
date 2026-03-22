import csv
from bs4 import BeautifulSoup
import re
import os

def clean_text(text):
    if not text:
        return ""
    # Replace non-breaking space and other whitespace characters
    text = text.replace('\xa0', ' ')
    text = re.sub(r'\s+', ' ', text)
    return text.strip()

def parse_html(file_path):
    with open(file_path, 'r', encoding='windows-1252', errors='ignore') as f:
        soup = BeautifulSoup(f, 'html.parser')

    data = []
    
    # In this Word-exported HTML, each race seems to be in its own section or table.
    # Let's find all spans that look like race titles.
    race_titles = soup.find_all('span', style=lambda s: s and 'Georgia' in s and '14.0pt' in s)
    
    for title_span in race_titles:
        race_name = clean_text(title_span.get_text())
        # Clean up the race name (fix encoding issues and extra spaces)
        race_name = race_name.replace("Â", "").replace("  ", " ")
        
        # Skip the main document header
        if "City of Chicago" in race_name and "Unofficial Results" in race_name:
            continue
            
        if not race_name or len(race_name) < 5:
            continue

        # Find the next table after this span that contains results
        next_table = title_span.find_next('table')
        while next_table:
            # Check if this table has a "Candidate" cell
            candidate_cell = next_table.find('span', string=re.compile(r'Candidate', re.I))
            if candidate_cell:
                # Found the results table!
                rows = next_table.find_all('tr')
                for row in rows:
                    cells = row.find_all('td')
                    if len(cells) < 3:
                        continue
                        
                    candidate = clean_text(cells[0].get_text())
                    
                    # Filter out header rows, empty rows, and rows that capture the whole table
                    if not candidate or candidate.lower() == 'candidate' or "Candidate Total" in candidate:
                        continue
                    
                    # If candidate name is too long, it might be the whole table content
                    if len(candidate) > 200:
                        continue

                    # Also skip "Precincts Reported" if it somehow got in here
                    if "Precincts Reported" in candidate:
                        continue

                    votes_text = clean_text(cells[2].get_text())
                    votes = votes_text.replace(',', '')
                    
                    percentage = ""
                    if len(cells) >= 4:
                        percentage = clean_text(cells[3].get_text())
                    
                    # One more check for sanity: votes should be numeric (or "Total Votes")
                    if not votes.isdigit() and candidate != "Total Votes":
                        continue

                    data.append({
                        'Race': race_name,
                        'Candidate': candidate,
                        'Votes': votes,
                        'Percentage': percentage
                    })
                break # Move to next race title
            
    return data

def main():
    input_file = 'data/2026_chicago_election_summary.html'
    output_file = 'data/2026_chicago_election_summary.csv'
    
    if not os.path.exists(input_file):
        print(f"Error: {input_file} not found")
        return

    print(f"Parsing {input_file}...")
    results = parse_html(input_file)
    
    if not results:
        print("No results found. Checking alternative parsing strategy...")
        # Fallback strategy if the first one fails due to complex nesting
        # (This is common with Word HTML)
        results = parse_html_alternative(input_file)

    if results:
        with open(output_file, 'w', newline='', encoding='utf-8') as f:
            writer = csv.DictWriter(f, fieldnames=['Race', 'Candidate', 'Votes', 'Percentage'])
            writer.writeheader()
            writer.writerows(results)
        print(f"Successfully converted to {output_file}")
        print(f"Extracted {len(results)} rows.")
    else:
        print("Failed to extract any data.")

def parse_html_alternative(file_path):
    # More robust but slower strategy: find all "Candidate" cells and work from there
    with open(file_path, 'r', encoding='windows-1252') as f:
        soup = BeautifulSoup(f, 'html.parser')
    
    data = []
    candidate_spans = soup.find_all('span', string=re.compile(r'^Candidate$', re.I))
    
    for span in candidate_spans:
        table = span.find_parent('table')
        if not table:
            continue
            
        # Find the race name by looking backwards for the 14pt Georgia span
        race_name = "Unknown Race"
        prev_elements = span.find_all_previous('span', style=lambda s: s and 'Georgia' in s and '14.0pt' in s)
        if prev_elements:
            race_name = clean_text(prev_elements[0].get_text())
            
        rows = table.find_all('tr')
        for row in rows:
            cells = row.find_all('td')
            if len(cells) < 3:
                continue
                
            candidate = clean_text(cells[0].get_text())
            if candidate.lower() == 'candidate' or not candidate:
                continue
                
            votes_text = clean_text(cells[2].get_text())
            votes = votes_text.replace(',', '')
            
            percentage = ""
            if len(cells) >= 4:
                percentage = clean_text(cells[3].get_text())
                
            data.append({
                'Race': race_name,
                'Candidate': candidate,
                'Votes': votes,
                'Percentage': percentage
            })
    return data

if __name__ == "__main__":
    main()
