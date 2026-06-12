const ApiResponse = {
    success: (res, { data = null, message = "Operación exitosa", statusCode = 200 } = {}) => {
        return res.status(statusCode).json({ success: true, message, data });
    },

    error: (res, { message = "Error interno del servidor", statusCode = 500, details = null } = {}) => {
        const body = { success: false, message };
        if (details) body.details = details;
        return res.status(statusCode).json(body);
    },
};

export default ApiResponse;
