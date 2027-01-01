from pathlib import Path
here=Path(__file__).resolve().parent
def get(name):
    return (here/name).read_text(encoding="utf-8")
report=get('layout.html').replace('/* V2CSS */',get('audit.css')).replace('/* RULES */',get('insights.js')).replace('/* APPLICATION */',get('app.js'))
(here/'desktop'/'report.html').write_text(report, encoding='utf-8')
