# T-005-B603: medición de la emisión y de las lecturas de presupuestos

**SC-002 sigue abierto.** Los tiempos de `run1` están muy por debajo de los objetivos, pero esa corrida no usó MinIO: su imagen no se pudo descargar en
el entorno donde se midió. El almacén fue un sustituto S3 dentro del mismo proceso (`s3-stand-in`): el cliente real (`minio-go`) le habla por
HTTP local y cada objeto se escribe a disco con *fsync*. Por eso `results-documents.json` dice `"within_targets": true` y
`"closes_the_criterion": false`. El criterio se cierra con la misma prueba contra MinIO, sin la variable `PERFBENCH_STORE`.

## Entorno de run1 (2027-01-02)

| Dato | Valor |
|---|---|
| Máquina | Contenedor en la nube, 4 CPU Intel Xeon a 2,30 GHz, 16 GB de memoria, Ubuntu 24.04.5; aplicación, base y almacén en la misma máquina |
| Versiones | Go 1.27.5, PostgreSQL 18.6 (`postgres@sha256:5a5a84b1…`), Docker 29.10.2, `gopdf` v0.41.0 |
| Código | commit `2989aa3` |
| Conexiones | *Pool* de 8 |
| Almacén | `s3-stand-in` (ver arriba) |

Los pedidos entran por el router y el middleware de producción, en el mismo proceso: no incluyen red ni TLS.

## Documentos: 5 a la vez, 200 medidos por fila después de 10 de calentamiento, 0 fallos

Logo PNG de 2.094.612 bytes y 2000 × 2000 con transparencia. Con 50 ítems, todos los textos están en su máximo (500 caracteres por ítem, 60 condiciones de
pago, 2.000 de condiciones y 2.000 de observaciones): un cuerpo de 46.887 bytes y un PDF de 14 páginas y 1,6 MB.

| Operación | Ítems | p50 | p95 | Máximo | Objetivo p95 |
|---|---|---|---|---|---|
| Vista previa | 5 | 210 ms | 315 ms | 390 ms | < 3.000 ms |
| **Emisión completa** | 5 | 236 ms | **315 ms** | 388 ms | < 3.000 ms |
| Vista previa | 50 | 223 ms | 324 ms | 433 ms | < 3.000 ms |
| **Emisión completa** | 50 | 268 ms | **356 ms** | 490 ms | < 3.000 ms |
| Autorización de la descarga pública | 5 | 2 ms | 4 ms | 7 ms | < 200 ms |
| Autorización de la descarga pública | 50 | 2 ms | 4 ms | 6 ms | < 200 ms |

Desglose de la emisión de 50 ítems (p50 / p95; los p95 de los pasos no se suman):

| Paso | p50 | p95 |
|---|---|---|
| Leer el borrador (transacción 1) | 17 ms | 82 ms |
| Empresa y logo | 6 ms | 41 ms |
| Generar el PDF | 191 ms | 239 ms |
| Put en el almacén | 9 ms | 25 ms |
| Confirmar (transacción 2) | 20 ms | 62 ms |

La autorización es el tiempo hasta que empieza la respuesta, sin la apertura del objeto en el almacén.

## Lecturas: 10.000 presupuestos en un solo proyecto, 200 medidas por fila después de 10 de calentamiento, 0 fallos

50.045 ítems, los 100 presupuestos más nuevos enviados, pedidos de a uno. No dependen del almacén.

| Lectura | p50 | p95 | Máximo | Objetivo p95 |
|---|---|---|---|---|
| Lista, primeros 100 (los enviados) | 11 ms | 13 ms | 15 ms | < 500 ms |
| Lista, últimos 100 | 22 ms | 27 ms | 35 ms | < 500 ms |
| Lista, filtro por enviados, 100 | 20 ms | 25 ms | 29 ms | < 500 ms |
| Lista por defecto (20) | 4 ms | 6 ms | 7 ms | < 500 ms |
| Ficha de un borrador de 50 ítems | 3 ms | 4 ms | 6 ms | < 500 ms |
| Ficha de un enviado de 5 ítems | 3 ms | 3 ms | 4 ms | < 500 ms |

## Qué se concluye

- El costo está en generar el PDF, y casi no depende de los ítems: pasar de 5 a 50 suma unos 40 ms de p95 a la emisión. Lo más probable es que lo domine el logo; no se midió sin logo.
- No hay un cuello que optimizar (T-005-B604): no se cambió ninguna consulta, índice ni límite.
- Para pasar los 3 s, la lectura del logo y el Put contra el almacén real tendrían que sumar más de 2,6 s. Es una cuenta, no una medición.

## Cómo repetirla

Con Docker y acceso a las imágenes del repositorio, sin nada más corriendo:

```sh
export PERFBENCH_ARTIFACT_DIR="$PWD/specs/005-presupuestos/evidencia/t-005-b603/run2" PERFBENCH_RUN=run2 PERFBENCH_COMMIT="$(git rev-parse --short HEAD)"
mkdir -p "$PERFBENCH_ARTIFACT_DIR"
go test -v -tags=bench -run '^TestQuoteEmissionBaseline$' -timeout 30m ./internal/testsupport/perfbench/ | tee "$PERFBENCH_ARTIFACT_DIR/log-documents.txt"
go test -v -tags=bench -run '^TestQuoteReadingBaseline$' -timeout 30m ./internal/testsupport/perfbench/ | tee "$PERFBENCH_ARTIFACT_DIR/log-readings.txt"
```

La primera cierra SC-002 si termina con `closes_the_criterion=true`. Si un p95 no cumple, la prueba falla y la decisión vuelve al diseño antes de recortar alcance.
Los `trace-*.csv` que deja la carpeta no hace falta guardarlos.
