use std::fs;

use image::{DynamicImage, ImageResult, RgbaImage};
use rand::Rng;
use resvg::{tiny_skia::Pixmap, usvg::{self, Transform, TreeParsing}};

pub fn get_image_data(image_path: String) -> ImageResult<DynamicImage> {
    let im: ImageResult<DynamicImage>; // unused values

    if !image_path.ends_with(".svg") {
        im = image::open(image_path.clone());

        return im;
    }

    let svg_content = fs::read_to_string(image_path.clone()).unwrap();
    let tree = usvg::Tree::from_str(&svg_content, &usvg::Options::default()).unwrap();
    let resvg_tree = resvg::Tree::from_usvg(&tree);

    let mut pixmap = Pixmap::new(
        tree.size.to_int_size().width(),
        tree.size.to_int_size().height(),
    )
    .unwrap();

    let mut pixmap_mut = pixmap.as_mut();
    resvg_tree.render(Transform::default(), &mut pixmap_mut);
    let encoded_data = pixmap_mut.to_owned().encode_png().unwrap();
    
    im = image::load_from_memory(&encoded_data);
    return im;
}

pub fn add_stroke(image: &mut RgbaImage, width: u32) {
    if width <= 0 {
        return;
    }

    let img_clone = image.clone();
    for (x, y, pixel) in image.enumerate_pixels_mut() {
        // skip if pixel is not transparent
        if pixel.0[3] < 240 {
            continue;
        }

        let mut set_black: bool = false;

        for neighbor_offset in 0..width {
            set_black = pixel_is_transparent(x - neighbor_offset, y, &img_clone)
                || pixel_is_transparent(x + neighbor_offset, y, &img_clone)
                || pixel_is_transparent(x, y - neighbor_offset, &img_clone)
                || pixel_is_transparent(x, y + neighbor_offset, &img_clone);
        }

        if set_black {
            pixel.0[0] = 0;
            pixel.0[1] = 0;
            pixel.0[2] = 0;
        }
    }
}

fn pixel_is_transparent(x: u32, y: u32, image: &RgbaImage) -> bool {
    let pixel: Option<&image::Rgba<u8>> = image.get_pixel_checked(x, y);
    if pixel.is_some() {
        if pixel.unwrap().0[3] < 240 {
            return true;
        }
        return false;
    }

    // also return true if we're out of bounds
    // --> since this method is only called on neighbouring pixels of anything that's not transparent, we should also draw a stroke here
    return true;
}

pub fn change_color(image: &mut RgbaImage) {
    let color_r = rand::thread_rng().gen_range(0..255);
    let color_g = rand::thread_rng().gen_range(0..255);
    let color_b = rand::thread_rng().gen_range(0..255);

    log::info!("Changing colors to [{color_r}, {color_g}, {color_b}]");

    for pixel in image.pixels_mut() {
        // starting to become transparent --> don't draw, skip pixel
        if pixel.0[3] <= 240 {
            continue;
        }

        pixel.0[0] = color_r;
        pixel.0[1] = color_g;
        pixel.0[2] = color_b;
    }
}