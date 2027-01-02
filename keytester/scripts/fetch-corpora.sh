#!/bin/sh
# Download the public-domain books from Project Gutenberg into keytester/corpora/,
# then concatenate them into corpora/combined.txt. Existing book files are kept;
# the combined file is always rebuilt.
set -e
dir="$(dirname "$0")/../corpora"
mkdir -p "$dir"

fetch() { # ID NAME
	out="$dir/$2.txt"
	[ -s "$out" ] && { echo "have $out"; return; }
	echo "fetching $out"
	curl -fsSL "https://www.gutenberg.org/cache/epub/$1/pg$1.txt" -o "$out.tmp"
	mv "$out.tmp" "$out"
}

# The live Project Gutenberg text may change over time, so results can differ
# slightly from the website's metrics. The exact editions used to reproduce
# those metrics were:
#
# | Book              | Bytes   | SHA-256                                                          | Header                                                                       | Source URL                                                                                 |
# |-------------------|---------|------------------------------------------------------------------|------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------|
# | tom-sawyer        | 416144  | fd216ed1b4cd5f5b811a62dad75e839324dc4e8e8a5c1957fd28ff27e6293ebf | Release Date: August 20, 2006 [EBook #74]                                    | https://web.archive.org/web/20060902065904id_/http://www.gutenberg.org/files/74/74.txt     |
# | sherlock-holmes   | 590099  | 671b7280d9f59f549285f2424b7502c6b648c4f9377d5af6faeeae00c2a24eaf | Release Date: March, 1999 [EBook #1661], Edition: 12                         | https://www.gutenberg.org/files/1661/old/advsh12.txt                                       |
# | don-quixote       | 2348274 | 971da4ddac856cbab94d7724dda3693446e61d075b8e77de9d4f9343500b9c2a | Release Date: July 27, 2004 [EBook #996], Last Updated: March 4, 2015        | https://www.gutenberg.org/files/996/old/996.txt                                            |
# | huckleberry-finn  | 597427  | f16319bbf4dd76189f8356adf4e09e4101c4c25dd508b1d9fadb2bed60a5e61b | Release Date: August 20, 2006 [EBook #76]                                    | https://web.archive.org/web/20090925100810id_/http://www.gutenberg.org/files/76/76.txt     |
# | moby-dick         | 1257289 | 92f1e2bfb8597beb27d6ebaa660ccf4bd20b3455b8966d381d7cc47579e0b013 | Last Updated: January 3, 2009, Posting Date: December 25, 2008 [EBook #2701] | https://web.archive.org/web/20090925140430id_/http://www.gutenberg.org/files/2701/2701.txt |
# | the-republic      | 1238989 | 8aa1601d4729d11c7c03ad3825740cbd1ae7ebb7ccf3acd7cc0eee1693cff329 | Posting Date: August 27, 2008 [EBook #1497]                                  | https://web.archive.org/web/20081226055634id_/http://www.gutenberg.org/files/1497/1497.txt |
# | war-of-the-worlds | 365444  | 5dbaf9263e0fd6163207a50852e00018759f677425f4f49898751b81fa7efaba | Release Date: July, 1992 [EBook #36]                                         | https://web.archive.org/web/20051025195928id_/http://www.gutenberg.org/files/36/36.txt     |
#
fetch 996  don-quixote
fetch 76   huckleberry-finn
fetch 74   tom-sawyer
fetch 36   war-of-the-worlds
fetch 2701 moby-dick
fetch 1497 the-republic
fetch 1661 sherlock-holmes

# Rebuild the combined file.
combined="$dir/combined.txt"
rm -f "$combined.tmp"
for name in don-quixote huckleberry-finn tom-sawyer war-of-the-worlds moby-dick the-republic sherlock-holmes; do
	cat "$dir/$name.txt" >> "$combined.tmp"
	printf '\n' >> "$combined.tmp"
done
mv "$combined.tmp" "$combined"
echo "wrote $combined"
