import ApiResponse from "../common/utils/response.js";
import { statsSchema } from "../schemas/stats.schema.js";
import * as statsService from "../services/stats.service.js";

export const calculate = (req, res, next) => {
    try {
        const { q, r } = statsSchema.parse(req.body);
        const data = statsService.calculateStats(q, r);
        ApiResponse.success(res, {
            data,
            message: "Estadísticas calculadas correctamente",
        });
    } catch (error) {
        next(error);
    }
};
