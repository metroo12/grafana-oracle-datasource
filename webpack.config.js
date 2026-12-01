const path = require('path');
const CopyPlugin = require('copy-webpack-plugin');
module.exports = {
 entry: './src/module.tsx',
 output: { path: path.resolve(__dirname,'dist'), filename:'module.js', library:{type:'amd'}, clean:false },
 resolve:{extensions:['.tsx','.ts','.js']},
 module:{rules:[{test:/\.tsx?$/,exclude:/node_modules/,use:'ts-loader'}]},
 externals: ['react','react-dom','@grafana/data','@grafana/runtime','@grafana/ui','rxjs'],
 plugins:[new CopyPlugin({patterns:[{from:'src/plugin.json',to:'plugin.json'},{from:'src/img',to:'img'}]})],
 optimization:{splitChunks:false,runtimeChunk:false}
};
