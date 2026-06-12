import { z } from "zod";

const matrixSchema = z.array(z.array(z.number())).refine(
    (rows) => rows.length > 0 && rows.every((row) => row.length > 0),
    { message: "La matriz no puede estar vacía" }
).refine(
    (rows) => rows.every((row) => row.length === rows[0].length),
    { message: "Todas las filas deben tener el mismo tamaño" }
);

export const statsSchema = z.object({
    q: matrixSchema,
    r: matrixSchema,
});
