# Bright stars (V <= 4.5) from the Yale Bright Star Catalogue, 5th ed. Input:
# bsc5.dat.gz from tdc-www.harvard.edu/catalogs/ (or CDS catalogue V/50), unzipped.
# usage: python3 -I stars.py <bsc5.dat>  -> Go source on stdout
import sys
rows = []
for line in open(sys.argv[1], encoding="latin-1"):
    if len(line) < 107 or not line[75:77].strip() or not line[102:107].strip():
        continue
    try:
        ra = (int(line[75:77]) + int(line[77:79]) / 60 + float(line[79:83]) / 3600) * 15
        dec = int(line[84:86]) + int(line[86:88]) / 60 + int(line[88:90]) / 3600
        if line[83] == "-":
            dec = -dec
        mag = float(line[102:107])
    except ValueError:
        continue
    if mag > 4.5:
        continue
    name = (line[7:10].strip() + " " + line[11:14].strip()).strip() if mag < 2.6 and line[7:10].strip() else ""
    rows.append((ra, dec, mag, name))
print("// Code generated from the Yale Bright Star Catalogue, 5th ed. (V/50), stars to V 4.5. DO NOT EDIT.")
print("package main\n")
print("var brightStars = []star{")
for ra, dec, mag, name in rows:
    print(f'\t{{{ra:.3f}, {dec:.3f}, {mag:.2f}, "{name}"}},')
print("}")
