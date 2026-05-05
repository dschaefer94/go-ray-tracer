# Szenario

Für das Projekt `GoTraicy` soll als erstes ein Reader implementiert werden, der 3D-Szenenbeschreibungen des Format `.scene` einlesen und für die Weiterverarbeitung bereitstellen soll. 

# Aufgabe

**Wichtig:** In dieser Aufgabe geht es nicht um eine perfekte Lösung, sondern um das Sammeln praktischer **Erfahrungen** mit I/O, Fehlerbehandlung, Kontrollstrukturen, Strings, Structs etc.


## Planen

- Analysiere das Format in `TwoSpheres.scene` und überlege welche Datentypen wir in Go bräuchten, um alle möglichen Entitäten einer Szenen dieser Art zu repräsentieren.
- Überlege dir eine Datenstruktur zum Organisieren der Szenenobjekte, sodass der Renderer anschließend einen intuitiven/einfachen Zugriff darauf hat. 

> Lichter, Materialien und Kugeln kann es mehrfach pro Szene geben!


## Umsetzen

Implementiere die Funktionalität in `scene_reader.go` und platziere diese Datei fachgerecht in die Ordnerstruktur des Projekts.

> Eventuell wichtige Pakete: `os`, `strconv`, `strings` ...

## Kontrollieren

- Prüfe die Leseroutine mit verschiedenen Szenen.
- Ist der Reader resistent auf Dateiformat-Fehler (z.B. wenn mehr als ein Whitespace zwischen den Werten verwendet wird, Leerzeilen, Kommentare etc.)?

## Bewerten

- Recherchiere was ein Lexer/Parser ist und wie das Prinzip funktioniert.
- Vergleiche das mit deiner Implementierung. Was sind Vor-, und Nachteile?