const { buildAssetsData } = require("../../utils/mobile-data");

Page({
  data: {
    assetsData: buildAssetsData()
  }
});
