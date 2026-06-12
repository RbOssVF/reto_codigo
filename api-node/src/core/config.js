import "dotenv/config";

const config = {
    port: parseInt(process.env.PORT, 10) || 3100,
    nodeEnv: process.env.NODE_ENV || "development",
    url_api_go: process.env.URL_API_GO || "http://localhost:3000",

    jwt: {
        api_key: process.env.API_KEY || "clavesupersecreta123",
    },
};

export default config;
