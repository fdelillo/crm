# Noto Sans

Fuentes estáticas que se embeben en los PDF que genera el backend (ADR-040; ADR-047 reutiliza los mismos
archivos). No se descargan en ejecución ni se usan las fuentes del equipo.

| Archivo | Versión | SHA-256 |
|---|---|---|
| `NotoSans-Regular.ttf` | 2.015 | `478c558ea716033cd60c03438f628dfa75694dcf6b5f6d505a2f05fd2b4f3823` |
| `NotoSans-Bold.ttf` | 2.015 | `1df075a380fc7cb898acf64c1f7b3b4dd780de3caa860178bf929de35817a913` |

- **Origen**: distribución oficial de Noto, repositorio `notofonts/notofonts.github.io`, commit
  `0a1451a5c3f2aa196656118fa9ef1195a2186d7a`, carpeta `fonts/NotoSans/hinted/ttf/`. Descargadas el 2027-01-01, sin modificar.
- **Licencia**: SIL Open Font License 1.1, en [OFL.txt](OFL.txt), copiada de `notofonts/latin-greek-cyrillic`, tag
  `NotoSans-v2.015`.
- **Para cambiarlas**: reemplazar los archivos, actualizar esta tabla y los digests de `notosans_test.go`. Un PDF ya emitido no
  se regenera.
