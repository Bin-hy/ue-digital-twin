<template>
  <div id="cesiumContainer" ref="cesiumContainer"></div>
  
  <button class="reset-camera-btn" @click="resetCamera" title="重置视角">
    <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
      <polyline points="9 22 9 12 15 12 15 22"></polyline>
    </svg>
    <span style="margin-left: 5px;">重置视角</span>
  </button>

  <div class="coordinate-panel">
    <div>相机位置:</div>
    <div>经度: {{ cameraInfo.longitude.toFixed(6) }}°</div>
    <div>纬度: {{ cameraInfo.latitude.toFixed(6) }}°</div>
    <div>高度: {{ cameraInfo.height.toFixed(2) }}米</div>
    <div>方向(Heading): {{ cameraInfo.heading.toFixed(1) }}°</div>
    <div>俯仰(Pitch): {{ cameraInfo.pitch.toFixed(1) }}°</div>
    <div style="margin-top: 5px;">鼠标位置:</div>
    <div>经度: {{ mouseInfo.longitude.toFixed(6) }}°</div>
    <div>纬度: {{ mouseInfo.latitude.toFixed(6) }}°</div>
    <div>高度: {{ mouseInfo.height.toFixed(2) }}米</div>
  </div>

  <!-- Pick Location Panel -->
  <div v-if="pickMode" class="pick-mode-panel">
    <h3>设置位置</h3>
    <p>正在为用户 <strong>{{ pickUserNickname }}</strong> 设置位置</p>
    <p>请点击地图选择新位置</p>
    <button class="cancel-btn" @click="cancelPick">取消</button>
  </div>

  <div v-if="selectedUser" class="user-info-panel">
    <h3>User Info</h3>
    <p><strong>Nickname:</strong> {{ selectedUser.nickname }}</p>
    <p><strong>SCode:</strong> {{ selectedUser.s_code }}</p>
    <p><strong>Gender:</strong> {{ selectedUser.gender }}</p>
    <p><strong>Age:</strong> {{ selectedUser.age }}</p>
    <!-- We could also show location if we have it in selectedUser, but currently fetchUserBasicInfo only returns basic info -->
    <button @click="selectedUser = null">Close</button>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, reactive, onUnmounted, shallowRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import * as Cesium from 'cesium';
import "cesium/Build/Cesium/Widgets/widgets.css";
import { fetchOnlineUserLocations, fetchUserBasicInfo, updateUserLocation, type UserBasic, type UserLocation } from '../../api';
import { ElMessage } from 'element-plus';
import manIcon from '../../assets/man.png';

const route = useRoute();
const router = useRouter();
const cesiumContainer = ref<HTMLDivElement | null>(null);
const viewerRef = shallowRef<Cesium.Viewer | null>(null);
const selectedUser = ref<UserBasic | null>(null);
let intervalId: any = null;

// Pick Mode State
const pickMode = ref(false);
const pickUserId = ref<number>(0);
const pickUserNickname = ref<string>('');

const resetCamera = () => {
  if (!viewerRef.value) return;
  
  viewerRef.value.camera.flyTo({
    destination: Cesium.Cartesian3.fromDegrees(113.567109, 23.311548, 295),
    orientation: {
      heading: Cesium.Math.toRadians(188),
      pitch: Cesium.Math.toRadians(-38.0),
      roll: 0.0
    },
    duration: 1.5 // 动画持续时间（秒）
  });
};

const cameraInfo = reactive({
  longitude: 0,
  latitude: 0,
  height: 0,
  heading: 0,
  pitch: 0
});

const mouseInfo = reactive({
  longitude: 0,
  latitude: 0,
  height: 0
});

const cancelPick = () => {
  pickMode.value = false;
  router.push({ name: 'Admin' });
};

onMounted(async () => {
  // Check for pick mode
  if (route.query.action === 'pick_location') {
    pickMode.value = true;
    pickUserId.value = Number(route.query.user_id);
    pickUserNickname.value = String(route.query.nickname || '');
  }

  if (!cesiumContainer.value) return;

  const viewer = new Cesium.Viewer(cesiumContainer.value, {
    animation: false,
    timeline: false,
    geocoder: false,
    homeButton: true,
    sceneModePicker: true,
    baseLayerPicker: true,
    navigationHelpButton: false,
    infoBox: false,
    selectionIndicator: false,
  });
  
  viewerRef.value = viewer;

  if (viewer.homeButton) {
    viewer.homeButton.viewModel.command.beforeExecute.addEventListener((e) => {
      e.cancel = true;
      resetCamera();
    });
  }

  (viewer.cesiumWidget.creditContainer as HTMLElement).style.display = "none";

  const updateCameraInfo = () => {
    const camera = viewer.camera;
    const cartographic = camera.positionCartographic;
    
    cameraInfo.longitude = Cesium.Math.toDegrees(cartographic.longitude);
    cameraInfo.latitude = Cesium.Math.toDegrees(cartographic.latitude);
    cameraInfo.height = cartographic.height;
    cameraInfo.heading = Cesium.Math.toDegrees(camera.heading);
    cameraInfo.pitch = Cesium.Math.toDegrees(camera.pitch);
  };

  viewer.camera.moveEnd.addEventListener(updateCameraInfo);
  updateCameraInfo();

  const handler = new Cesium.ScreenSpaceEventHandler(viewer.scene.canvas);
  handler.setInputAction((movement: any) => {
    const cartesian = viewer.scene.pickPosition(movement.endPosition);
    if (cartesian) {
      const cartographic = Cesium.Cartographic.fromCartesian(cartesian);
      mouseInfo.longitude = Cesium.Math.toDegrees(cartographic.longitude);
      mouseInfo.latitude = Cesium.Math.toDegrees(cartographic.latitude);
      mouseInfo.height = cartographic.height;
    } else {
      const cartesianEllipsoid = viewer.camera.pickEllipsoid(movement.endPosition, viewer.scene.globe.ellipsoid);
      if (cartesianEllipsoid) {
        const cartographic = Cesium.Cartographic.fromCartesian(cartesianEllipsoid);
        mouseInfo.longitude = Cesium.Math.toDegrees(cartographic.longitude);
        mouseInfo.latitude = Cesium.Math.toDegrees(cartographic.latitude);
        mouseInfo.height = 0;
      }
    }
  }, Cesium.ScreenSpaceEventType.MOUSE_MOVE);

  // Click Handler
  handler.setInputAction(async (movement: any) => {
    if (pickMode.value) {
        // Pick Location Logic
        let cartesian = viewer.scene.pickPosition(movement.position);
        if (!cartesian) {
             const cartesianEllipsoid = viewer.camera.pickEllipsoid(movement.position, viewer.scene.globe.ellipsoid);
             if (cartesianEllipsoid) {
                 cartesian = cartesianEllipsoid;
             }
        }

        if (cartesian) {
            const cartographic = Cesium.Cartographic.fromCartesian(cartesian);
            const lng = Cesium.Math.toDegrees(cartographic.longitude);
            const lat = Cesium.Math.toDegrees(cartographic.latitude);
            const alt = cartographic.height;
            
            try {
                await updateUserLocation(pickUserId.value, lat, lng, alt);
                ElMessage.success(`位置设置成功 (高度: ${alt.toFixed(2)}米)`);
                // Refresh entities immediately
                fetchAndDrawLocations();
                // Optionally exit pick mode or ask user
                pickMode.value = false;
                router.push({ name: 'Admin' });
            } catch (error) {
                ElMessage.error('设置位置失败');
            }
        }
        return;
    }

    // Normal Select Logic
    const pickedObject = viewer.scene.pick(movement.position);
    if (Cesium.defined(pickedObject) && pickedObject.id) {
        const entity = pickedObject.id;
        if (typeof entity.id === 'string' && entity.id.startsWith('user_')) {
            const userId = entity.id.split('_')[1];
            const userInfo = await fetchUserBasicInfo(userId);
            if (userInfo) {
                selectedUser.value = userInfo;
            }
        }
    }
  }, Cesium.ScreenSpaceEventType.LEFT_CLICK);

  const updateEntities = (locations: UserLocation[]) => {
    locations.forEach(loc => {
        const entityId = `user_${loc.user_id}`;
        
        let entity = viewer.entities.getById(entityId);
        // Use altitude from location, or default to 0
        const position = Cesium.Cartesian3.fromDegrees(loc.longitude, loc.latitude, loc.altitude || 0);
        
        if (entity) {
            entity.position = new Cesium.ConstantPositionProperty(position);
            if (entity.label) {
                entity.label.text = new Cesium.ConstantProperty(loc.nickname);
            }
        } else {
            viewer.entities.add({
                id: entityId,
                position: position,
                billboard: {
                    image: manIcon,
                    width: 32,
                    height: 32,
                    verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
                    heightReference: Cesium.HeightReference.NONE,
                    disableDepthTestDistance: Number.POSITIVE_INFINITY
                },
                label: {
                    text: loc.nickname,
                    font: '14pt monospace',
                    style: Cesium.LabelStyle.FILL_AND_OUTLINE,
                    outlineWidth: 2,
                    verticalOrigin: Cesium.VerticalOrigin.BOTTOM,
                    pixelOffset: new Cesium.Cartesian2(0, -35), // Offset label above the billboard
                    heightReference: Cesium.HeightReference.NONE,
                    disableDepthTestDistance: Number.POSITIVE_INFINITY
                }
            });
        }
    });
  };

  const fetchAndDrawLocations = async () => {
      const locations = await fetchOnlineUserLocations();
      updateEntities(locations);
  };

  fetchAndDrawLocations();
  intervalId = setInterval(fetchAndDrawLocations, 5000);

  try {
    const tileset = await Cesium.Cesium3DTileset.fromUrl(
      '/cesium-xd/cesium-xd/tileset.json'
    );
    
    viewer.scene.primitives.add(tileset);
    
    viewer.camera.setView({
      destination: Cesium.Cartesian3.fromDegrees(113.567109, 23.311548,295),
      orientation: {
        heading: Cesium.Math.toRadians(188),
        pitch: Cesium.Math.toRadians(-38.0),
        roll: 0.0
      }
    });
    
    setTimeout(updateCameraInfo, 100);
    console.log('Cesium 3D Tiles loaded successfully');
  } catch (error) {
    console.error('Error loading Cesium 3D Tiles:', error);
  }
});

onUnmounted(() => {
    if (intervalId) clearInterval(intervalId);
});
</script>

<style scoped>
#cesiumContainer {
  width: 100%;
  height: 100vh;
  margin: 0;
  padding: 0;
  overflow: hidden;
}

.reset-camera-btn {
  position: absolute;
  top: 20px;
  left: 20px;
  z-index: 100;
  padding: 8px 12px;
  background-color: rgba(48, 51, 54, 0.9);
  color: #edffff;
  border: 1px solid #444;
  border-radius: 4px;
  cursor: pointer;
  font-family: sans-serif;
  font-size: 14px;
  transition: background-color 0.2s;
  display: flex;
  align-items: center;
  box-shadow: 0 1px 4px rgba(0,0,0,0.3);
}

.reset-camera-btn:hover {
  background-color: #48b;
  border-color: #aef;
  box-shadow: 0 0 8px rgba(255,255,255,0.2);
}

.reset-camera-btn svg {
  margin-right: 6px;
}

.coordinate-panel {
  position: absolute;
  bottom: 20px;
  left: 20px;
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 10px;
  border-radius: 4px;
  font-family: monospace;
  pointer-events: none;
  z-index: 100;
}

.user-info-panel {
  position: absolute;
  top: 20px;
  right: 20px;
  background: rgba(255, 255, 255, 0.95);
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.3);
  z-index: 100;
  color: #333;
  min-width: 200px;
}

.user-info-panel h3 {
    margin-top: 0;
    margin-bottom: 15px;
    border-bottom: 1px solid #eee;
    padding-bottom: 10px;
}

.user-info-panel button {
    margin-top: 15px;
    padding: 8px 16px;
    background-color: #007bff;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    width: 100%;
}

.user-info-panel button:hover {
    background-color: #0056b3;
}

.pick-mode-panel {
  position: absolute;
  top: 80px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(48, 51, 54, 0.9);
  color: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.5);
  z-index: 200;
  text-align: center;
  min-width: 300px;
}

.pick-mode-panel h3 {
  margin-top: 0;
  color: #aef;
}

.cancel-btn {
  margin-top: 10px;
  padding: 8px 20px;
  background-color: #d9534f;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.cancel-btn:hover {
  background-color: #c9302c;
}
</style>
