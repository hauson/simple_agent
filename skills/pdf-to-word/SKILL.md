---
name: pdf-to-word
description: Convert PDF files to Word documents (.docx) using Python's pdf2docx library. Use when the user asks to convert PDF to Word, transform PDF to docx format, or needs to extract PDF content into an editable Word document.
allowed-tools: Read, Write, Bash
---

# PDF to Word Converter

Convert PDF files to Word documents (.docx) format, preserving formatting as much as possible.

## Usage

User provides: `$ARGUMENTS` (path to PDF file or "file.pdf output.docx" format)

## Prerequisites

Install the required Python package:
```bash
pip install pdf2docx
```

## Conversion Process

1. **Parse arguments** - Extract PDF path from $ARGUMENTS
   - Single argument: `/path/to/file.pdf` → Output to `file.docx` in same directory
   - Two arguments: `input.pdf output.docx` → Use specified output path

2. **Validate input**
   - Check if PDF file exists
   - Verify the path is a valid PDF file

3. **Perform conversion** using pdf2docx:
   ```python
   from pdf2docx import Converter

   pdf_file = "path/to/input.pdf"
   docx_file = "path/to/output.docx"

   cv = Converter(pdf_file)
   cv.convert(docx_file)
   cv.close()
   ```

4. **Handle errors**:
   - If pdf2docx is not installed, inform user to run: `pip install pdf2docx`
   - If file doesn't exist or is not a PDF, report error clearly
   - Report conversion progress if available

5. **Report result**:
   - Success: Show output file path and confirm conversion completed
   - Failure: Explain what went wrong and suggest solutions

## Output Format

Always report:
- Input file path
- Output file path
- Conversion status (success/failure)
- Any warnings or issues encountered

Example response:
```
✓ Converted: /path/to/input.pdf → /path/to/input.docx
Conversion completed successfully.
```

## Notes

- pdf2docx preserves basic formatting but may not capture complex layouts perfectly
- Scanned PDFs (images) will not convert properly - OCR preprocessing would be needed
- Large files may take some time to convert
- The output .docx file can be opened in Microsoft Word, Google Docs, or LibreOffice
