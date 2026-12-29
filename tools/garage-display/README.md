# Garage Display

A prototype display font for the logo, large headings and figures: squared letters in the style of late 1980s instrument clusters. Bold only, with Russian, Belarusian, Polish and English letters. No application uses it yet.

- `build.py`: the source. Glyphs are centre lines expanded to outlines.
- `GarageDisplay-Bold.ttf`, `GarageDisplay-Bold.woff2`: build output; do not edit by hand.
- `specimen.html`: open in a browser to see every glyph and try your own text.

Rebuild from the repository root:

```bash
uv run --with fonttools --with brotli --with shapely python tools/garage-display/build.py
```

Known gaps: curves are short straight segments, kerning covers only the most visible pairs, and `&`, `@`, `°`, `×` and `ї` are missing.
