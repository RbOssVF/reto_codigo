import ApiResponse from "../common/utils/response.js";

export const errorHandler = (err, req, res, next) => {
    if (err.name === "ZodError") {
        return ApiResponse.error(res, {
            message: "Error de validación",
            statusCode: 400,
            details: err.errors,
        });
    }

    ApiResponse.error(res, {
        message: err.message || "Error interno del servidor",
        statusCode: err.statusCode || 500,
    });
};
