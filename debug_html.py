#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.12"
# dependencies = [
#     "beautifulsoup4",
#     "niquests",
# ]
# ///
"""Parse and print the structure of the Palmia lunch menu page."""

import niquests as requests
from bs4 import BeautifulSoup

URL = "https://www.palmia.fi/ravintola/jarvenpaan-yhteiskoulu/"

html = requests.get(URL).text
soup = BeautifulSoup(html, "html.parser")
menu = soup.find("div", class_="menu-content")

if not menu:
    print("ERROR: No div.menu-content found")
    raise SystemExit(1)

tabs = menu.find_all("button", class_="aromi-menu-week-tab-button")
print("Week tabs:", [t.get_text(strip=True) for t in tabs])

for week_div in menu.find_all(class_=lambda c: c and ("aromi-this-week" in c or "aromi-next-week" in c)):
    classes = " ".join(week_div.get("class", []))
    print(f"\n=== {classes} ===")
    for day in week_div.find_all("div", class_="aromi-menu-day"):
        day_name_el = day.find(class_="aromi-menu-day-name")
        print(f"\n  Day: {day_name_el.get_text(strip=True) if day_name_el else '?'}")
        for meal in day.find_all("div", class_="aromi-menu-day-meal"):
            if meal.find_parent(id=lambda x: x and x.startswith("aromi-popup")):
                continue
            cat = meal.find("span", class_="aromi-menu-meal-category")
            names = meal.find_all(class_="aromi-menu-day-meal-name")
            diets = meal.find_all("strong", class_="diet-character")
            print(f"    [{cat.get_text(strip=True) if cat else '?'}]")
            for n in names:
                print(f"      <{n.name}> {n.get_text(strip=True)}")
            if diets:
                print(f"      Allergens: {[d.get_text(strip=True) for d in diets]}")
