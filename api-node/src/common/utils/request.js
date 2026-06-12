import axios from "axios";
import config from "../../core/config.js";

export const request = async ({ url, method = "GET", data = null, auth = false }) => {
    try {
        const headers = { "Content-Type": "application/json" };

        if (auth) {
            headers["Authorization"] = `Bearer ${config.jwt.secret}`;
        }

        const response = await axios({ method, url, data, headers });
        return response.data;
    } catch (error) {
        const message = error.response?.data?.message || error.message || "Error en la petición";
        throw new Error(message);
    }
};
